// Package password holds the accounts that sign in with an email and a password:
// registration, confirmation of the address, check of the credentials and reset of a forgotten
// password.
package password

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"
	"unicode/utf8"
	"uuid"

	"github.com/Chezrush/AREA/authkit/storage"
	"github.com/Chezrush/AREA/authkit/verification"
)

// Store is the part of storage that the accounts use.
type Store interface {
	storage.Accounts
	storage.Registrations
	storage.Confirmations
	storage.PasswordResets
}

// Hasher hashes passwords.
type Hasher interface {
	HashPassword(password string) string
	// VerifyPassword fails only when hash cannot be read.
	VerifyPassword(password, hash string) (bool, error)
}

// Secrets hashes passwords and makes tokens: authkit does no cryptography itself.
type Secrets interface {
	Hasher
	verification.Secrets
}

// Mailer sends the emails that carry a token. Its errors never name the recipient.
type Mailer interface {
	SendConfirmation(ctx context.Context, to, locale, token string) error
	SendPasswordReset(ctx context.Context, to, locale, token string) error
}

// Clock is the time source.
type Clock interface{ Now() time.Time }

// Settings are the limits of the accounts.
type Settings struct {
	ConfirmationTTL time.Duration
	ResetTTL        time.Duration // how long a password reset link works
	SendTimeout     time.Duration // bound of one confirmation email
	HashConcurrency int           // password hashes computed at once
	// Language turns the tag of a registration into the supported language that the account keeps.
	// Nil keeps the default of the database.
	Language func(tag string) string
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
	hasher   Hasher
	tokens   verification.Secrets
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
	// resets holds one token per reset e-mail being prepared, sending counts them.
	resets  chan struct{}
	sending sync.WaitGroup
}

// New returns the use cases.
func New(store Store, secrets Secrets, mailer Mailer, clock Clock, settings Settings, logger *slog.Logger) *Accounts {
	return &Accounts{
		store: store, hasher: secrets, tokens: secrets, mailer: mailer, clock: clock, settings: settings, logger: logger,
		hashing:     make(chan struct{}, settings.HashConcurrency),
		unknownHash: secrets.HashPassword(secrets.NewToken()),
		resets:      make(chan struct{}, resetsAtOnce),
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
func (a *Accounts) Register(ctx context.Context, r Registration) (storage.User, error) {
	if invalid := checkRegistration(r.Email, r.Password); len(invalid) > 0 {
		return storage.User{}, invalid
	}
	if utf8.RuneCountInString(r.IdempotencyKey) > maxKeyLength {
		return storage.User{}, ErrKeyTooLong
	}
	ctx, cancel := context.WithTimeout(ctx, registerSends*a.settings.SendTimeout)
	defer cancel()
	// A second round, for a request that lost a race: it then sees the winner.
	for range 2 {
		existing, err := a.store.Account(ctx, r.Email)
		switch {
		case notFound(err):
		case err != nil:
			return storage.User{}, err
		default:
			first, done, err := a.settle(ctx, existing, r)
			if done || err != nil {
				return first, err
			}
		}
		user, err := a.create(ctx, r)
		if !errors.Is(err, storage.ErrEmailTaken) {
			return user, err
		}
	}
	return storage.User{}, emailTaken()
}

// settle decides what an existing account means for a registration. Done: user
// is the answer. Not done and no error: the account was abandoned and is gone.
func (a *Accounts) settle(ctx context.Context, existing storage.Account, r Registration) (user storage.User, done bool, err error) {
	replay := r.IdempotencyKey != "" && r.IdempotencyKey == existing.RegistrationKey
	if replay {
		same, err := a.verifyPassword(ctx, r.Password, existing.PasswordHash)
		if err != nil {
			return storage.User{}, false, err
		}
		if !same {
			return storage.User{}, false, ErrKeyReused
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
		return storage.User{}, false, ErrInProgress
	case existing.Confirmed, running:
		return storage.User{}, false, emailTaken()
	}
	return storage.User{}, false, a.store.RemoveUnconfirmed(ctx, existing.ID)
}

func (a *Accounts) create(ctx context.Context, r Registration) (storage.User, error) {
	passwordHash, err := a.hashPassword(ctx, r.Password)
	if err != nil {
		return storage.User{}, err
	}
	token := verification.New(a.tokens)
	now := a.clock.Now()
	var locale string
	if a.settings.Language != nil {
		locale = a.settings.Language(r.Locale)
	}
	user, err := a.store.CreateAccount(ctx, storage.NewAccount{
		ID:              uuid.NewV7(),
		Email:           r.Email,
		PasswordHash:    passwordHash,
		RegistrationKey: r.IdempotencyKey,
		Locale:          locale,
		ConfirmationID:  uuid.NewV7(),
		TokenHash:       token.Hash,
		TokenExpiresAt:  now.Add(a.settings.ConfirmationTTL),
		CreatedAt:       now,
	})
	if err != nil {
		return storage.User{}, err
	}

	sendCtx, cancel := context.WithTimeout(ctx, a.settings.SendTimeout)
	defer cancel()
	sendErr := a.mailer.SendConfirmation(sendCtx, user.Email, r.Locale, token.Value)

	// What follows must happen even when the caller has given up.
	ctx, cancelAfter := context.WithTimeout(context.WithoutCancel(ctx), a.settings.SendTimeout)
	defer cancelAfter()
	if sendErr != nil {
		a.logger.ErrorContext(ctx, "confirmation email not sent", slog.String("user_id", user.ID.String()), slog.Any("error", sendErr))
		if err := a.store.RemoveUnconfirmed(ctx, user.ID); err != nil {
			a.logger.ErrorContext(ctx, "unsent account not removed", slog.String("user_id", user.ID.String()), slog.Any("error", err))
		}
		return storage.User{}, fmt.Errorf("%w: %w", ErrEmailNotSent, sendErr)
	}
	if err := a.store.CompleteRegistration(ctx, user.ID, a.clock.Now()); err != nil {
		// The request succeeded, but a later registration of this address will
		// take the account for abandoned and send a new link.
		a.logger.ErrorContext(ctx, "registration not marked complete", slog.String("user_id", user.ID.String()), slog.Any("error", err))
	}
	return user, nil
}

// ConfirmEmail confirms the account of a token received by email. It asks for
// the password of the registration: whoever owns the address may not be the
// person who registered it. A wrong password leaves the token usable.
func (a *Accounts) ConfirmEmail(ctx context.Context, token, password string) error {
	if !verification.Plausible(token) {
		return ErrInvalidToken
	}
	if invalid := checkPassword(password); len(invalid) > 0 {
		return invalid
	}
	tokenHash := a.tokens.HashToken(token)
	passwordHash, err := a.store.ConfirmationPasswordHash(ctx, tokenHash, a.clock.Now())
	if notFound(err) {
		return ErrInvalidToken
	}
	if err != nil {
		return err
	}
	right, err := a.verifyPassword(ctx, password, passwordHash)
	if err != nil {
		return err
	}
	if !right {
		return ValidationError{{FieldPassword, Wrong}}
	}
	// The account may have been replaced since: its token is then gone.
	err = a.store.ConfirmEmail(ctx, tokenHash, a.clock.Now())
	if notFound(err) {
		return ErrInvalidToken
	}
	return err
}

// Authenticate returns the confirmed account of these credentials. An unknown
// email and a wrong password give the same error, after the same hashing work.
func (a *Accounts) Authenticate(ctx context.Context, email, password string) (storage.User, error) {
	if invalid := checkLogin(email, password); len(invalid) > 0 {
		return storage.User{}, invalid
	}
	account, err := a.store.Account(ctx, email)
	known := err == nil
	if notFound(err) {
		account.PasswordHash = a.unknownHash
	} else if err != nil {
		return storage.User{}, err
	}
	right, err := a.verifyPassword(ctx, password, account.PasswordHash)
	switch {
	case err != nil:
		return storage.User{}, err
	case !known || !right:
		return storage.User{}, ErrWrongCredentials
	case !account.Confirmed:
		return storage.User{}, ErrNotConfirmed
	}
	return account.User, nil
}
