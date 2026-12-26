// Package identity holds the configuration of the identity service.
package identity

import (
	"errors"
	"fmt"
	"net/mail"
	"net/url"
	"time"
)

// minConfirmationTTL is how long the contract keeps an idempotency key: the key
// goes away with an account that is never confirmed, or that is replaced.
const minConfirmationTTL = 24 * time.Hour

// Config is the configuration of identity, read from IDENTITY_* variables.
type Config struct {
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
	// SessionTTL is how long a session lasts. Using it does not extend it.
	SessionTTL time.Duration `env:"SESSION_TTL" envDefault:"168h"`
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
	if c.SessionTTL <= 0 {
		errs = append(errs, errors.New("IDENTITY_SESSION_TTL must be positive"))
	}
	if c.ConfirmationTTL < minConfirmationTTL {
		errs = append(errs, fmt.Errorf("IDENTITY_CONFIRMATION_TTL must be at least %s", minConfirmationTTL))
	}
	if u, err := url.Parse(c.ConfirmationURL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.Fragment != "" {
		errs = append(errs, errors.New("IDENTITY_CONFIRMATION_URL must be an http or https URL without a fragment"))
	}
	return errors.Join(errs...)
}
