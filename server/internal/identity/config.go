// Package identity holds the configuration of the identity service.
package identity

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/mail"
	"net/url"
	"time"

	"github.com/Chezrush/AREA/authkit/secondfactor/passkey"

	"github.com/Chezrush/AREA/server/internal/platform/crypto"
)

// exampleTOTPKey is the key of .env.example. It is public, so only development may use it.
const exampleTOTPKey = "area-dev-only-totp-key-32-bytes!"

// minConfirmationTTL is how long the contract keeps an idempotency key: the key
// goes away with an account that is never confirmed, or that is replaced.
const minConfirmationTTL = 24 * time.Hour

// Config is the configuration of identity, read from IDENTITY_* variables.
type Config struct {
	SignInConfig

	Environment string `env:"ENVIRONMENT" envDefault:"development"`
	// TOTPKey encrypts the TOTP secrets: 32 bytes in base64.
	TOTPKey string `env:"TOTP_KEY"`
	// The relying party of the passkeys: the domain they are bound to, the name authenticators
	// show, and the web origins that may use them. One per host (ADR 0027).
	WebAuthnRPID    string   `env:"WEBAUTHN_RP_ID"   envDefault:"localhost"`
	WebAuthnRPName  string   `env:"WEBAUTHN_RP_NAME" envDefault:"AREA"`
	WebAuthnOrigins []string `env:"WEBAUTHN_ORIGINS" envDefault:"http://localhost:8080"`

	SMTPAddr     string `env:"SMTP_ADDR"     envDefault:"mailpit:1025"`
	SMTPUsername string `env:"SMTP_USERNAME"`
	SMTPPassword string `env:"SMTP_PASSWORD"`
	SMTPFrom     string `env:"SMTP_FROM"     envDefault:"no-reply@area.localhost"`
	// SMTPTimeout bounds one email. A registration may take twice as long.
	SMTPTimeout     time.Duration `env:"SMTP_TIMEOUT"     envDefault:"5s"`
	HashConcurrency int           `env:"HASH_CONCURRENCY" envDefault:"4"`
	// ConfirmationURL is the client page that receives the token of the email.
	ConfirmationURL string        `env:"CONFIRMATION_URL" envDefault:"http://localhost:8080/confirm-email"`
	ConfirmationTTL time.Duration `env:"CONFIRMATION_TTL" envDefault:"24h"`
	// PasswordResetURL is the client page that receives the token of the reset e-mail.
	PasswordResetURL string        `env:"PASSWORD_RESET_URL" envDefault:"http://localhost:8080/reset-password"`
	PasswordResetTTL time.Duration `env:"PASSWORD_RESET_TTL" envDefault:"1h"`
	// A session ends when it has not been used for its idle lifetime, and at the
	// latest its maximum lifetime after it was opened.
	SessionIdleTTL time.Duration `env:"SESSION_IDLE_TTL" envDefault:"720h"`
	SessionMaxTTL  time.Duration `env:"SESSION_MAX_TTL"  envDefault:"2160h"`
	// The same for the sessions opened for the back-office.
	BackOfficeSessionIdleTTL time.Duration `env:"BACKOFFICE_SESSION_IDLE_TTL" envDefault:"30m"`
	BackOfficeSessionMaxTTL  time.Duration `env:"BACKOFFICE_SESSION_MAX_TTL"  envDefault:"8h"`
	// ReauthWindow is how long a proof of identity, the sign-in included, is recent
	// enough for a sensitive operation.
	ReauthWindow time.Duration `env:"REAUTH_WINDOW" envDefault:"10m"`
	// EventMaxAttempts is how often the e-mail of an event is tried. The delay grows as the fourth
	// power of the attempt, in seconds: 15 attempts span about a day and a half.
	EventMaxAttempts int `env:"EVENT_MAX_ATTEMPTS" envDefault:"15"`
	EventConcurrency int `env:"EVENT_CONCURRENCY"  envDefault:"2"`
}

// Validate refuses a configuration that registration cannot work with.
func (c Config) Validate() error {
	var errs []error
	if _, err := mail.ParseAddress(c.SMTPFrom); err != nil {
		errs = append(errs, fmt.Errorf("IDENTITY_SMTP_FROM: %w", err))
	}
	if c.SMTPTimeout <= 0 {
		errs = append(errs, errors.New("IDENTITY_SMTP_TIMEOUT must be positive"))
	}
	if c.HashConcurrency <= 0 {
		errs = append(errs, errors.New("IDENTITY_HASH_CONCURRENCY must be positive"))
	}
	for _, lifetime := range []struct {
		prefix    string
		idle, max time.Duration
	}{
		{"IDENTITY_SESSION", c.SessionIdleTTL, c.SessionMaxTTL},
		{"IDENTITY_BACKOFFICE_SESSION", c.BackOfficeSessionIdleTTL, c.BackOfficeSessionMaxTTL},
	} {
		if lifetime.idle <= 0 {
			errs = append(errs, fmt.Errorf("%s_IDLE_TTL must be positive", lifetime.prefix))
		}
		if lifetime.max < lifetime.idle {
			errs = append(errs, fmt.Errorf("%s_MAX_TTL must be at least %s_IDLE_TTL", lifetime.prefix, lifetime.prefix))
		}
	}
	if c.ReauthWindow <= 0 {
		errs = append(errs, errors.New("IDENTITY_REAUTH_WINDOW must be positive"))
	}
	if c.EventMaxAttempts < 1 {
		errs = append(errs, errors.New("IDENTITY_EVENT_MAX_ATTEMPTS must be at least 1"))
	}
	if c.EventConcurrency < 1 {
		errs = append(errs, errors.New("IDENTITY_EVENT_CONCURRENCY must be at least 1"))
	}
	if c.ConfirmationTTL < minConfirmationTTL {
		errs = append(errs, fmt.Errorf("IDENTITY_CONFIRMATION_TTL must be at least %s", minConfirmationTTL))
	}
	if c.PasswordResetTTL < time.Minute {
		errs = append(errs, errors.New("IDENTITY_PASSWORD_RESET_TTL must be at least 1m"))
	}
	for _, page := range []struct{ name, url string }{
		{"IDENTITY_CONFIRMATION_URL", c.ConfirmationURL},
		{"IDENTITY_PASSWORD_RESET_URL", c.PasswordResetURL},
	} {
		if u, err := url.Parse(page.url); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.Fragment != "" {
			errs = append(errs, fmt.Errorf("%s must be an http or https URL without a fragment", page.name))
		}
	}
	if err := c.RelyingParty().Validate(); err != nil {
		errs = append(errs, fmt.Errorf("IDENTITY_WEBAUTHN_*: %w", err))
	}
	errs = append(errs, c.validateSignIn())
	return errors.Join(errs...)
}

// RelyingParty returns the relying party of the passkeys.
func (c Config) RelyingParty() passkey.RelyingParty {
	return passkey.RelyingParty{ID: c.WebAuthnRPID, Name: c.WebAuthnRPName, Origins: c.WebAuthnOrigins}
}

// TOTPEnvelope returns the encryption of the TOTP secrets, or why the key cannot be used. The
// error never quotes the value.
func (c Config) TOTPEnvelope() (*crypto.Envelope, error) {
	key, err := base64.StdEncoding.DecodeString(c.TOTPKey)
	if err != nil || len(key) != crypto.KeySize {
		return nil, fmt.Errorf("IDENTITY_TOTP_KEY must be %d bytes in base64 (openssl rand -base64 32)", crypto.KeySize)
	}
	if string(key) == exampleTOTPKey && c.Environment != "development" {
		return nil, errors.New("IDENTITY_TOTP_KEY is the public key of .env.example: it is refused outside development")
	}
	return crypto.NewEnvelope(key)
}
