// Package connector holds the configuration of the connector service.
package connector

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"time"

	"github.com/Chezrush/AREA/server/internal/platform/crypto"
)

// exampleKey is the key of .env.example. It is public, so only development may use it.
const exampleKey = "area-dev-only-token-key-32-bytes"

// Config is the configuration of connector, read from CONNECTOR_* variables.
type Config struct {
	// TokenKey encrypts third-party secrets: 32 bytes in base64. It is secret.
	TokenKey    string `env:"TOKEN_KEY"`
	Environment string `env:"ENVIRONMENT" envDefault:"development"`
	// OAuthRedirectURL is the public URL of /v1/oauth/callback, registered at
	// every provider.
	OAuthRedirectURL string        `env:"OAUTH_REDIRECT_URL" envDefault:"http://localhost:8080/api/v1/oauth/callback"`
	OAuthStateTTL    time.Duration `env:"OAUTH_STATE_TTL"    envDefault:"10m"`
	// TokenRefreshMargin refreshes a token that expires within it.
	TokenRefreshMargin time.Duration `env:"TOKEN_REFRESH_MARGIN" envDefault:"1m"`
	// ProviderTimeout bounds one call to a provider.
	ProviderTimeout          time.Duration `env:"PROVIDER_TIMEOUT"            envDefault:"8s"`
	ProviderMaxResponseBytes int64         `env:"PROVIDER_MAX_RESPONSE_BYTES" envDefault:"5242880"`
}

// Validate refuses a configuration that the authorization flow cannot work with.
func (c Config) Validate() error {
	var errs []error
	if u, err := url.Parse(c.OAuthRedirectURL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.RawQuery != "" || u.Fragment != "" {
		errs = append(errs, errors.New("CONNECTOR_OAUTH_REDIRECT_URL must be an http or https URL without query or fragment"))
	}
	if c.OAuthStateTTL <= 0 {
		errs = append(errs, errors.New("CONNECTOR_OAUTH_STATE_TTL must be positive"))
	}
	if c.TokenRefreshMargin < 0 {
		errs = append(errs, errors.New("CONNECTOR_TOKEN_REFRESH_MARGIN cannot be negative"))
	}
	if c.ProviderTimeout <= 0 {
		errs = append(errs, errors.New("CONNECTOR_PROVIDER_TIMEOUT must be positive"))
	}
	if c.ProviderMaxResponseBytes <= 0 {
		errs = append(errs, errors.New("CONNECTOR_PROVIDER_MAX_RESPONSE_BYTES must be positive"))
	}
	return errors.Join(errs...)
}

// Envelope returns the encryption of third-party secrets, or why the key cannot
// be used. The error never quotes the value.
func (c Config) Envelope() (*crypto.Envelope, error) {
	key, err := base64.StdEncoding.DecodeString(c.TokenKey)
	if err != nil || len(key) != crypto.KeySize {
		return nil, fmt.Errorf("CONNECTOR_TOKEN_KEY must be %d bytes in base64 (openssl rand -base64 32)", crypto.KeySize)
	}
	if string(key) == exampleKey && c.Environment != "development" {
		return nil, errors.New("CONNECTOR_TOKEN_KEY is the public key of .env.example: it is refused outside development")
	}
	return crypto.NewEnvelope(key)
}
