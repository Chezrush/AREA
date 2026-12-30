// Package app holds the use cases of identity: registration, email confirmation
// and sessions. It knows neither gRPC nor SQL.
package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
	"unicode/utf8"
	"uuid"

	"github.com/Chezrush/AREA/authkit/storage"

	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/crypto"
)

// Errors of the store.
var (
	ErrNotFound   = storage.ErrNotFound
	ErrEmailTaken = storage.ErrEmailTaken
)

// User is a local account, as authkit stores it.
type User = storage.User

// Account is a user with what only the use cases may read.
type Account = storage.Account

// NewAccount is an account to create, with its email confirmation.
type NewAccount = storage.NewAccount

// Store persists the accounts and the sessions.
type Store = storage.Store

// Mailer sends the confirmation email. Its errors never name the recipient.
type Mailer interface {
	SendConfirmation(ctx context.Context, to, locale, token string) error
}

// Clock is the time source.
type Clock interface{ Now() time.Time }

// Settings are the limits of the accounts.
type Settings struct {
	SessionTTL      time.Duration
	ConfirmationTTL time.Duration
	SendTimeout     time.Duration // bound of one confirmation email
	HashConcurrency int           // password hashes computed at once
}

// A registration is bounded by two send timeouts, and what follows its email by
// a third one. An account without a sent email that is older than that has been
// abandoned: nobody is still working on it.
const (
	registerSends  = 2
	abandonedSends = registerSends + 1
)

// Accounts runs the use cases.
type Accounts struct {
	store    Store
	mailer   Mailer
	clock    Clock
	settings Settings
	logger   *slog.Logger
	// hashing holds one token per running argon2id computation: each takes
	// 19 MiB, on a route that anyone can call.
	hashing chan struct{}
	// unknownHash is verified when no account has the email of a login, which
	// then takes as long as with a known one.
	unknownHash string
}

// New returns the use cases.
func New(store Store, mailer Mailer, clock Clock, settings Settings, logger *slog.Logger) *Accounts {
	return &Accounts{
		store: store, mailer: mailer, clock: clock, settings: settings, logger: logger,
		hashing:     make(chan struct{}, settings.HashConcurrency),
		unknownHash: crypto.HashPassword(crypto.NewToken()),
	}
}

// Registration is one request to create an account.
type Registration struct {
	Email          string
	Password       string
	IdempotencyKey string
	Locale         string
}

// Register creates an unconfirmed account and sends the confirmation email. It
// replaces an account that was never confirmed, whose link then stops working.
// If the email cannot be sent, no account is left behind.
func (a *Accounts) Register(ctx context.Context, r Registration) (User, error) {
	if fields := checkRegistration(r.Email, r.Password); len(fields) > 0 {
		return User{}, apperr.Invalid(fields...)
	}
	if utf8.RuneCountInString(r.IdempotencyKey) > maxKeyLength {
		return User{}, apperr.New(apperr.RequestValidationFailed, "The idempotency key has more than 255 characters.")
	}
	ctx, cancel := context.WithTimeout(ctx, registerSends*a.settings.SendTimeout)
	defer cancel()
	// A second round, for a request that lost a race: it then sees the winner.
	for range 2 {
		existing, err := a.store.Account(ctx, r.Email)
		switch {
		case errors.Is(err, ErrNotFound):
		case err != nil:
			return User{}, fmt.Errorf("register: %w", err)
		default:
			first, done, err := a.settle(ctx, existing, r)
			if done || err != nil {
				return first, err
			}
		}
		user, err := a.create(ctx, r)
		if !errors.Is(err, ErrEmailTaken) {
			return user, err
		}
	}
	return User{}, emailTaken()
}

// settle decides what an existing account means for a registration. Done: user
// is the answer. Not done and no error: the account was abandoned and is gone.
func (a *Accounts) settle(ctx context.Context, existing Account, r Registration) (user User, done bool, err error) {
	replay := r.IdempotencyKey != "" && r.IdempotencyKey == existing.RegistrationKey
	if replay {
		same, err := a.verifyPassword(ctx, r.Password, existing.PasswordHash)
		if err != nil {
			return User{}, false, err
		}
		if !same {
			return User{}, false, apperr.New(apperr.IdempotencyKeyReused, "This idempotency key was used with another request.")
		}
	}
	sent := existing.RegistrationDone || existing.Confirmed
	running := !sent && a.clock.Now().Sub(existing.CreatedAt) < abandonedSends*a.settings.SendTimeout
	switch {
	case replay && sent:
		first := existing.User
		first.Confirmed = false
		return first, true, nil
	case replay && running:
		return User{}, false, apperr.New(apperr.IdempotencyInProgress, "The first request with this key is still running.")
	case existing.Confirmed, running:
		return User{}, false, emailTaken()
	}
	if err := a.store.RemoveUnconfirmed(ctx, existing.ID); err != nil {
		return User{}, false, fmt.Errorf("remove abandoned account: %w", err)
	}
	return User{}, false, nil
}

func (a *Accounts) create(ctx context.Context, r Registration) (User, error) {
	passwordHash, err := a.hashPassword(ctx, r.Password)
	if err != nil {
		return User{}, err
	}
	token := crypto.NewToken()
	now := a.clock.Now()
	user, err := a.store.CreateAccount(ctx, NewAccount{
		ID:              uuid.NewV7(),
		Email:           r.Email,
		PasswordHash:    passwordHash,
		RegistrationKey: r.IdempotencyKey,
		ConfirmationID:  uuid.NewV7(),
		TokenHash:       crypto.HashToken(token),
		TokenExpiresAt:  now.Add(a.settings.ConfirmationTTL),
		CreatedAt:       now,
	})
	if err != nil {
		return User{}, fmt.Errorf("register: %w", err)
	}

	sendCtx, cancel := context.WithTimeout(ctx, a.settings.SendTimeout)
	defer cancel()
	sendErr := a.mailer.SendConfirmation(sendCtx, user.Email, r.Locale, token)

	// What follows must happen even when the caller has given up.
	ctx, cancelAfter := context.WithTimeout(context.WithoutCancel(ctx), a.settings.SendTimeout)
	defer cancelAfter()
	if sendErr != nil {
		a.logger.ErrorContext(ctx, "confirmation email not sent", slog.String("user_id", user.ID.String()), slog.Any("error", sendErr))
		if err := a.store.RemoveUnconfirmed(ctx, user.ID); err != nil {
			a.logger.ErrorContext(ctx, "unsent account not removed", slog.String("user_id", user.ID.String()), slog.Any("error", err))
		}
		return User{}, apperr.Wrap(apperr.ServerUnavailable, sendErr, "")
	}
	if err := a.store.CompleteRegistration(ctx, user.ID, a.clock.Now()); err != nil {
		// The request succeeded, but a later registration of this address will
		// take the account for abandoned and send a new link.
		a.logger.ErrorContext(ctx, "registration not marked complete", slog.String("user_id", user.ID.String()), slog.Any("error", err))
	}
	return user, nil
}

// Limits of the API contract, in characters.
const (
	maxKeyLength   = 255
	maxTokenLength = 256
)

// ConfirmEmail confirms the account of a token received by email. It asks for
// the password of the registration: whoever owns the address may not be the
// person who registered it. A wrong password leaves the token usable.
func (a *Accounts) ConfirmEmail(ctx context.Context, token, password string) error {
	invalid := apperr.New(apperr.AuthInvalidConfirmationToken, "This confirmation link is unknown, expired or already used.")
	if token == "" || len(token) > maxTokenLength {
		return invalid
	}
	if fields := checkPassword(password); len(fields) > 0 {
		return apperr.Invalid(fields...)
	}
	tokenHash := crypto.HashToken(token)
	passwordHash, err := a.store.ConfirmationPasswordHash(ctx, tokenHash, a.clock.Now())
	if errors.Is(err, ErrNotFound) {
		return invalid
	}
	if err != nil {
		return fmt.Errorf("confirm email: %w", err)
	}
	right, err := a.verifyPassword(ctx, password, passwordHash)
	if err != nil {
		return err
	}
	if !right {
		return apperr.Invalid(apperr.Field{Pointer: "/password", Code: apperr.AuthInvalidCredentials, Message: "This is not the password of the registration."})
	}
	// The account may have been replaced since: its token is then gone.
	err = a.store.ConfirmEmail(ctx, tokenHash, a.clock.Now())
	if errors.Is(err, ErrNotFound) {
		return invalid
	}
	if err != nil {
		return fmt.Errorf("use confirmation token: %w", err)
	}
	return nil
}

func emailTaken() error {
	return apperr.Invalid(apperr.Field{Pointer: "/email", Code: apperr.AuthEmailTaken, Message: "An account already uses this email."})
}
