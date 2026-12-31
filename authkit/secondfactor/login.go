// Package secondfactor is the second step of a sign-in (ADR 0027). A right password of an account
// with a second factor opens a login challenge, not a session: single use, short, with few
// attempts. The session is opened once a method accepts its proof.
//
// A method is a value of [Method]: a new one is added to [New] without changing the challenge.
package secondfactor

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"
	"uuid"

	"github.com/Chezrush/AREA/authkit/principal"
	"github.com/Chezrush/AREA/authkit/session"
	"github.com/Chezrush/AREA/authkit/storage"
	"github.com/Chezrush/AREA/authkit/verification"
)

// The limits of a challenge.
const (
	ChallengeLifetime = 5 * time.Minute
	MaxAttempts       = 5
)

// Errors of the use cases.
var (
	// ErrChallengeExpired means that the challenge is unknown, expired, already used or has had too
	// many attempts: the password has to be given again.
	ErrChallengeExpired = errors.New("secondfactor: the login challenge is over")
	// ErrRefused refuses a proof, or a method that the account does not have.
	ErrRefused = errors.New("secondfactor: the proof is not accepted")
)

// Proof is what the user gives for the second step. A method reads the fields it needs.
type Proof struct {
	Code      string // of the authenticator application, or a recovery code
	Assertion []byte // of a passkey: the JSON of the PublicKeyCredential

	// challenge is the token of the sign-in, set by Complete: a ceremony is bound to it.
	challenge string
}

// Opener opens the session of an accepted proof. tx is the transaction of the method, so that the
// proof and the session are kept together, or nil when the method has none.
type Opener func(ctx context.Context, tx storage.SessionCreator) error

// Method is one way to pass the second step.
type Method interface {
	// Name is the name of the method in the session and for the clients.
	Name() string
	// Enrolled says whether the account can use the method.
	Enrolled(ctx context.Context, userID uuid.UUID) (bool, error)
	// Pass checks a proof and calls open once it holds. It returns ErrRefused otherwise.
	Pass(ctx context.Context, userID uuid.UUID, proof Proof, open Opener) error
}

// Store is what the sign-in uses.
type Store interface {
	storage.LoginChallenges
	// HasSecondFactor reports a confirmed factor, whether or not a method of the sign-in offers it.
	HasSecondFactor(ctx context.Context, userID uuid.UUID) (bool, error)
	// Roles returns the platform roles of an account, none for a user of the product.
	Roles(ctx context.Context, userID uuid.UUID) ([]principal.Role, error)
}

// Clock is the time source.
type Clock interface{ Now() time.Time }

// Login runs the use cases.
type Login struct {
	store    Store
	sessions *session.Sessions
	tokens   verification.Secrets
	clock    Clock
	logger   *slog.Logger
	methods  []Method
}

// New returns the use cases, with the methods in the order in which they are offered.
func New(store Store, sessions *session.Sessions, tokens verification.Secrets, clock Clock, logger *slog.Logger, methods ...Method) *Login {
	return &Login{store: store, sessions: sessions, tokens: tokens, clock: clock, logger: logger, methods: methods}
}

// Required says whether signing in to the account takes a second step: it has a factor. Recovery
// codes follow the factors, and do not count on their own.
func (l *Login) Required(ctx context.Context, userID uuid.UUID) (bool, error) {
	required, err := l.store.HasSecondFactor(ctx, userID)
	if err != nil {
		return false, fmt.Errorf("second step: %w", err)
	}
	return required, nil
}

// methodsOf returns the methods that the account can use for its second step.
func (l *Login) methodsOf(ctx context.Context, userID uuid.UUID) ([]string, error) {
	var names []string
	for _, method := range l.methods {
		enrolled, err := method.Enrolled(ctx, userID)
		if err != nil {
			return nil, fmt.Errorf("second step methods: %w", err)
		}
		if enrolled {
			names = append(names, method.Name())
		}
	}
	return names, nil
}

// Challenge is a second step that is waited for.
type Challenge struct {
	Token     string // the secret of the client, given only here
	Methods   []string
	ExpiresAt time.Time
}

// Challenge is called once the password of an account is right. It returns nil when the account has
// no second factor: the caller opens the session. An account with a factor that no method offers
// still gets a challenge, never a session: only its recovery codes, if any, pass it.
//
// backOffice asks for a back-office session, which the challenge records. It is then never nil
// without an error: session.ErrBackOfficeRefused refuses an account that is not one of the staff or
// has no second factor.
func (l *Login) Challenge(ctx context.Context, userID uuid.UUID, backOffice bool) (*Challenge, error) {
	if backOffice {
		roles, err := l.store.Roles(ctx, userID)
		if err != nil {
			return nil, fmt.Errorf("second step: %w", err)
		}
		if !(principal.Principal{UserID: userID, Roles: roles}).Staff() {
			return nil, session.ErrBackOfficeRefused
		}
	}
	required, err := l.Required(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !required {
		if backOffice {
			return nil, session.ErrBackOfficeRefused
		}
		return nil, nil //nolint:nilnil // no factor, no challenge: the caller opens the session
	}
	methods, err := l.methodsOf(ctx, userID)
	if err != nil {
		return nil, err
	}
	token := verification.New(l.tokens)
	now := l.clock.Now()
	challenge := &Challenge{Token: token.Value, Methods: methods, ExpiresAt: now.Add(ChallengeLifetime)}
	err = l.store.CreateLoginChallenge(ctx, storage.NewLoginChallenge{
		ID: uuid.NewV7(), UserID: userID, TokenHash: token.Hash, CreatedAt: now, ExpiresAt: challenge.ExpiresAt,
		BackOffice: backOffice,
	})
	if err != nil {
		return nil, fmt.Errorf("open login challenge: %w", err)
	}
	l.logger.InfoContext(ctx, "second_step.challenged", slog.String("user_id", userID.String()))
	return challenge, nil
}

// Pending returns the account that a live challenge waits for, without counting an attempt: a method
// that has to prepare its proof starts here. It returns ErrChallengeExpired.
func (l *Login) Pending(ctx context.Context, token string) (storage.User, error) {
	if !verification.Plausible(token) {
		return storage.User{}, ErrChallengeExpired
	}
	challenge, err := l.store.LoginChallenge(ctx, l.tokens.HashToken(token), l.clock.Now(), MaxAttempts)
	if errors.Is(err, storage.ErrNotFound) {
		return storage.User{}, ErrChallengeExpired
	}
	if err != nil {
		return storage.User{}, fmt.Errorf("pending second step: %w", err)
	}
	return challenge.User, nil
}

// Completed is the session that the second step opened.
type Completed struct {
	session.Opened

	User         storage.User
	SecondFactor session.SecondFactor
}

// Complete passes the second step of a challenge and opens its session, of two steps. Every call on
// a live challenge counts as an attempt, whatever its outcome.
func (l *Login) Complete(ctx context.Context, token, method string, proof Proof) (Completed, error) {
	if !verification.Plausible(token) {
		return Completed{}, ErrChallengeExpired
	}
	now := l.clock.Now()
	challenge, err := l.store.TryLoginChallenge(ctx, l.tokens.HashToken(token), now, MaxAttempts)
	if errors.Is(err, storage.ErrNotFound) {
		return Completed{}, ErrChallengeExpired
	}
	if err != nil {
		return Completed{}, fmt.Errorf("complete second step: %w", err)
	}
	methods, err := l.methodsOf(ctx, challenge.User.ID)
	if err != nil {
		return Completed{}, err
	}
	if !slices.Contains(methods, method) {
		// The method is not logged: it is whatever the caller sent.
		l.refused(ctx, challenge.User.ID)
		return Completed{}, ErrRefused
	}
	chosen := l.methods[slices.IndexFunc(l.methods, func(m Method) bool { return m.Name() == method })]
	proof.challenge = token
	completed := Completed{User: challenge.User, SecondFactor: session.SecondFactor{Method: method, At: now}}
	err = chosen.Pass(ctx, challenge.User.ID, proof, func(ctx context.Context, tx storage.SessionCreator) error {
		sessions := l.sessions
		if tx != nil {
			sessions = sessions.In(tx)
		}
		completed.Opened, err = sessions.Open(ctx, session.Opening{
			UserID: challenge.User.ID, BackOffice: challenge.BackOffice,
			SecondFactor: &completed.SecondFactor, ChallengeID: challenge.ID,
		})
		return err
	})
	// A role removed since the password ends a back-office sign-in.
	if errors.Is(err, storage.ErrChallengeSpent) || errors.Is(err, session.ErrBackOfficeRefused) {
		return Completed{}, ErrChallengeExpired
	}
	if errors.Is(err, ErrRefused) {
		l.refused(ctx, challenge.User.ID, slog.String("method", method))
	}
	if err != nil {
		return Completed{}, fmt.Errorf("complete second step: %w", err)
	}
	return completed, nil
}

// refused logs a refused proof: the account, never the code nor the challenge.
func (l *Login) refused(ctx context.Context, userID uuid.UUID, attrs ...slog.Attr) {
	l.logger.LogAttrs(ctx, slog.LevelWarn, "second_step.refused", append(attrs, slog.String("user_id", userID.String()))...)
}
