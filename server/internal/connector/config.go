// Package connector holds the configuration of the connector service.
package connector

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"slices"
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
	// MobileReturnURLs are the only links that an authorization started by the
	// app may come back to.
	MobileReturnURLs []string `env:"MOBILE_RETURN_URLS" envDefault:"area://services"`
	// TokenRefreshMargin refreshes a token that expires within it.
	TokenRefreshMargin time.Duration `env:"TOKEN_REFRESH_MARGIN" envDefault:"1m"`
	// ProviderTimeout bounds one call to a provider.
	ProviderTimeout time.Duration `env:"PROVIDER_TIMEOUT"            envDefault:"8s"`
	// RevokeTimeout bounds the revocation of a deleted connection.
	RevokeTimeout            time.Duration `env:"REVOKE_TIMEOUT"              envDefault:"3s"`
	ProviderMaxResponseBytes int64         `env:"PROVIDER_MAX_RESPONSE_BYTES" envDefault:"5242880"`
	// PollBatchEvents and PollBatchBytes cap the events of one poll.
	PollBatchEvents int `env:"POLL_BATCH_EVENTS" envDefault:"100"`
	PollBatchBytes  int `env:"POLL_BATCH_BYTES"  envDefault:"1048576"`
	// ExecutionLease is how long a running reaction holds its idempotency key: it is
	// stopped after half of it.
	ExecutionLease time.Duration `env:"EXECUTION_LEASE" envDefault:"1m"`
	// ExecutionRetention is how long the outputs of a reaction are kept.
	ExecutionRetention time.Duration `env:"EXECUTION_RETENTION" envDefault:"72h"`
	// OptionsTimeout bounds one request for the choices of a parameter.
	OptionsTimeout time.Duration `env:"OPTIONS_TIMEOUT" envDefault:"4s"`
	// OptionsCacheTTL is how long the choices are kept in memory, and
	// OptionsCacheSize how many of them.
	OptionsCacheTTL  time.Duration `env:"OPTIONS_CACHE_TTL"  envDefault:"60s"`
	OptionsCacheSize int           `env:"OPTIONS_CACHE_SIZE" envDefault:"50000"`
	// AIModelImpl names the implementation of the model behind the AI provider.
	AIModelImpl string `env:"AI_MODEL_IMPL" envDefault:"deterministic"`
	// AIPromptsDir is the folder of the versioned prompts.
	AIPromptsDir string `env:"AI_PROMPTS_DIR" envDefault:"/etc/area/prompts"`
}

// maxBatchBytes stays below the message limit of gRPC, 4 MiB, with room for
// what surrounds the events, which maxBatchEvents bounds.
const (
	maxBatchBytes  = 3 << 20
	maxBatchEvents = 1000
)

// isAppLink accepts the custom scheme of an app, or an https link that it is
// associated with. Without an authority, a scheme such as javascript would pass.
func isAppLink(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme != "" && u.Scheme != "http" && u.Host != "" && u.User == nil && u.RawQuery == "" && !u.ForceQuery && u.Fragment == ""
}

// saveMargin is the time to store what a provider answered at the last moment.
const saveMargin = 2 * time.Second

// CloseTimeout is how long the stop of the service waits for the calls to
// providers that go on without their caller. The stop_grace_period of Compose
// counts it.
func (c Config) CloseTimeout() time.Duration {
	return max(c.ProviderTimeout, c.RevokeTimeout) + saveMargin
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
	if len(c.MobileReturnURLs) == 0 || slices.ContainsFunc(c.MobileReturnURLs, func(link string) bool { return !isAppLink(link) }) {
		errs = append(errs, errors.New("CONNECTOR_MOBILE_RETURN_URLS must be links such as area://services, separated by commas, without query, fragment or http"))
	}
	if c.TokenRefreshMargin < 0 {
		errs = append(errs, errors.New("CONNECTOR_TOKEN_REFRESH_MARGIN cannot be negative"))
	}
	if c.ProviderTimeout <= 0 {
		errs = append(errs, errors.New("CONNECTOR_PROVIDER_TIMEOUT must be positive"))
	}
	if c.RevokeTimeout <= 0 {
		errs = append(errs, errors.New("CONNECTOR_REVOKE_TIMEOUT must be positive"))
	}
	if c.ProviderMaxResponseBytes <= 0 {
		errs = append(errs, errors.New("CONNECTOR_PROVIDER_MAX_RESPONSE_BYTES must be positive"))
	}
	if c.PollBatchEvents <= 0 || c.PollBatchEvents > maxBatchEvents {
		errs = append(errs, fmt.Errorf("CONNECTOR_POLL_BATCH_EVENTS must be between 1 and %d", maxBatchEvents))
	}
	if c.PollBatchBytes <= 0 || c.PollBatchBytes > maxBatchBytes {
		errs = append(errs, fmt.Errorf("CONNECTOR_POLL_BATCH_BYTES must be between 1 and %d", maxBatchBytes))
	}
	// Half of the lease bounds a reaction: enough to refresh a token, then call the
	// provider. When that call is refused and the token refreshed once more, or when
	// the refresh has to wait for others, the next call only starts if a whole
	// ProviderTimeout is left; otherwise nothing is sent and engine tries again.
	if c.ExecutionLease < 4*c.ProviderTimeout {
		errs = append(errs, errors.New("CONNECTOR_EXECUTION_LEASE must be at least four times CONNECTOR_PROVIDER_TIMEOUT"))
	}
	if c.ExecutionRetention <= c.ExecutionLease {
		errs = append(errs, errors.New("CONNECTOR_EXECUTION_RETENTION must be longer than CONNECTOR_EXECUTION_LEASE"))
	}
	if c.OptionsTimeout <= 0 {
		errs = append(errs, errors.New("CONNECTOR_OPTIONS_TIMEOUT must be positive"))
	}
	if c.OptionsCacheTTL <= 0 {
		errs = append(errs, errors.New("CONNECTOR_OPTIONS_CACHE_TTL must be positive"))
	}
	if c.OptionsCacheSize <= 0 {
		errs = append(errs, errors.New("CONNECTOR_OPTIONS_CACHE_SIZE must be positive"))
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
