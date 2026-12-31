// Package app holds the use cases of identity: it adapts the authkit library to
// this service. It knows neither gRPC nor SQL.
package app

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/Chezrush/AREA/authkit/password"
	"github.com/Chezrush/AREA/authkit/principal"
	"github.com/Chezrush/AREA/authkit/secondfactor"
	"github.com/Chezrush/AREA/authkit/secondfactor/enrolment"
	"github.com/Chezrush/AREA/authkit/secondfactor/passkey"
	"github.com/Chezrush/AREA/authkit/secondfactor/recovery"
	"github.com/Chezrush/AREA/authkit/secondfactor/totp"
	"github.com/Chezrush/AREA/authkit/session"
	"github.com/Chezrush/AREA/authkit/storage"

	"github.com/Chezrush/AREA/server/internal/platform/crypto"
	"github.com/Chezrush/AREA/server/internal/platform/lang"
)

// User is an account, without any secret.
type User = storage.User

// Registration is one request to create an account.
type Registration = password.Registration

// Session is a live session and its user.
type Session struct {
	User User
	// Token is the secret of the client. Only Login gives it.
	Token     string
	ExpiresAt time.Time // unless the session is used before
	// MaxExpiresAt is when the session ends at the latest. Only Login gives it.
	MaxExpiresAt   time.Time
	Level          session.Level
	SecondFactorAt time.Time // zero without a second step
	BackOffice     bool      // a session of the back-office
	// Roles are the platform roles of the user. Only ValidateSession gives them.
	Roles []principal.Role
	// SecondStep is set by Login alone, instead of a session, when the account has a second factor.
	SecondStep *secondfactor.Challenge
	// EnrolmentRequired says that SecondStep is the challenge of a first enrollment, for a member
	// of the staff without TOTP: StartStaffEnrolment takes it, not CompleteSecondStep.
	EnrolmentRequired bool
}

// Secrets gives authkit the cryptography of platform/crypto (contract § 17).
type Secrets struct{}

// HashPassword returns the argon2id hash of a password.
func (Secrets) HashPassword(value string) string { return crypto.HashPassword(value) }

// VerifyPassword tells whether value gives hash.
func (Secrets) VerifyPassword(value, hash string) (bool, error) {
	return crypto.VerifyPassword(value, hash)
}

// NewToken returns a random secret.
func (Secrets) NewToken() string { return crypto.NewToken() }

// HashToken returns what the database keeps of a token.
func (Secrets) HashToken(token string) []byte { return crypto.HashToken(token) }

// RandomBytes returns n bytes from a cryptographic source.
func (Secrets) RandomBytes(n int) []byte { return crypto.RandomBytes(n) }

// The second factor gets its cryptography the same way.
var (
	_ recovery.Secrets = Secrets{}
	_ totp.Cipher      = (*crypto.Envelope)(nil)
)

// Settings are the limits of the accounts and of their sessions.
type Settings struct {
	Sessions        session.Settings
	ConfirmationTTL time.Duration
	ResetTTL        time.Duration // how long a password reset link works
	SendTimeout     time.Duration // bound of one confirmation email
	HashConcurrency int           // password hashes computed at once
	ReauthWindow    time.Duration // how long a proof of identity is recent
	RelyingParty    passkey.RelyingParty
}

// Store is what identity keeps.
type Store interface {
	storage.Store
	totp.Store
	recovery.Store
	secondfactor.Store
	passkey.Store
	enrolment.Store
}

// Mailer sends the emails that a use case waits for.
type Mailer interface {
	password.Mailer
	enrolment.Mailer
}

// Accounts runs the use cases.
type Accounts struct {
	accounts   *password.Accounts
	sessions   *session.Sessions
	reauth     *session.Reauthentication
	totp       *totp.Authenticator
	codes      *recovery.Codes
	second     *secondfactor.Login
	passkeys   *passkey.Passkeys
	enrolments *enrolment.Enrolments
}

// New returns the use cases. cipher seals the TOTP secrets. It refuses a relying party that
// browsers would not work with.
func New(store Store, cipher totp.Cipher, mailer Mailer, clock password.Clock, settings Settings, logger *slog.Logger) (*Accounts, error) {
	accounts := password.New(store, Secrets{}, mailer, clock, password.Settings{
		ConfirmationTTL: settings.ConfirmationTTL,
		ResetTTL:        settings.ResetTTL,
		SendTimeout:     settings.SendTimeout,
		HashConcurrency: settings.HashConcurrency,
		Language:        lang.Normalize,
	}, logger)
	sessions := session.New(store, Secrets{}, clock, settings.Sessions)
	reauth := session.NewReauthentication(sessions, store, settings.ReauthWindow)
	authenticator := totp.New(store, cipher, Secrets{}, clock, totpIssuer, logger)
	codes := recovery.New(store, Secrets{}, clock, logger)
	passkeys, err := passkey.New(settings.RelyingParty, store, Secrets{}, clock, logger)
	if err != nil {
		return nil, fmt.Errorf("identity: %w", err)
	}
	second := secondfactor.New(store, sessions, Secrets{}, clock, logger,
		secondfactor.TOTP(authenticator), secondfactor.Passkeys(passkeys), secondfactor.RecoveryCodes(codes))
	return &Accounts{
		accounts: accounts, sessions: sessions, reauth: reauth, passkeys: passkeys,
		totp: authenticator, codes: codes, second: second,
		enrolments: enrolment.New(store, authenticator, sessions, Secrets{}, mailer, clock, settings.SendTimeout, logger),
	}, nil
}

// Register creates an unconfirmed account and sends the confirmation email.
func (a *Accounts) Register(ctx context.Context, r Registration) (User, error) {
	user, err := a.accounts.Register(ctx, r)
	return user, apiError(err)
}

// ConfirmEmail confirms the account of a token received by email.
func (a *Accounts) ConfirmEmail(ctx context.Context, token, secret string) error {
	return apiError(a.accounts.ConfirmEmail(ctx, token, secret))
}
