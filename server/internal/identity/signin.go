package identity

import (
	"errors"
	"fmt"
	"time"

	"github.com/Chezrush/AREA/authkit"
	"github.com/Chezrush/AREA/authkit/federation"
	"github.com/Chezrush/AREA/authkit/providers/google"
	"github.com/Chezrush/AREA/authkit/providers/microsoft"

	"github.com/Chezrush/AREA/server/internal/platform/egress"
)

// SignInConfig is the part of Config about the external sign-in providers. A provider without a
// client ID and a secret is not offered.
type SignInConfig struct {
	GoogleClientID        string            `env:"GOOGLE_CLIENT_ID"`
	GoogleClientSecret    federation.Secret `env:"GOOGLE_CLIENT_SECRET"`
	MicrosoftClientID     string            `env:"MICROSOFT_CLIENT_ID"`
	MicrosoftClientSecret federation.Secret `env:"MICROSOFT_CLIENT_SECRET"`
	MicrosoftTenant       string            `env:"MICROSOFT_TENANT" envDefault:"common"`
	// The bounds of one call to a provider.
	ProviderTimeout          time.Duration `env:"PROVIDER_TIMEOUT"            envDefault:"5s"`
	ProviderMaxResponseBytes int64         `env:"PROVIDER_MAX_RESPONSE_BYTES" envDefault:"1048576"`
}

// NewLibrary returns authkit with the configured providers, which it calls through the outbound
// client of platform/egress. It calls none of them.
func (c SignInConfig) NewLibrary() (*authkit.Library, error) {
	client, err := egress.New(egress.Config{Timeout: c.ProviderTimeout, MaxResponseBytes: c.ProviderMaxResponseBytes})
	if err != nil {
		return nil, fmt.Errorf("identity: %w", err)
	}
	library, err := authkit.New(authkit.Config{Providers: c.providers(), HTTPClient: client})
	if err != nil {
		return nil, fmt.Errorf("identity: %w", err)
	}
	return library, nil
}

func (c SignInConfig) providers() []authkit.Provider {
	var providers []authkit.Provider
	if c.GoogleClientID != "" {
		providers = append(providers, google.New(c.GoogleClientID, c.GoogleClientSecret))
	}
	if c.MicrosoftClientID != "" {
		providers = append(providers, microsoft.New(c.MicrosoftClientID, c.MicrosoftClientSecret, c.MicrosoftTenant))
	}
	return providers
}

// validateSignIn refuses half a registration, which is a mistake rather than a choice.
func (c SignInConfig) validateSignIn() error {
	var errs []error
	if (c.GoogleClientID == "") != c.GoogleClientSecret.IsZero() {
		errs = append(errs, errors.New("IDENTITY_GOOGLE_CLIENT_ID and IDENTITY_GOOGLE_CLIENT_SECRET must be set together"))
	}
	if (c.MicrosoftClientID == "") != c.MicrosoftClientSecret.IsZero() {
		errs = append(errs, errors.New("IDENTITY_MICROSOFT_CLIENT_ID and IDENTITY_MICROSOFT_CLIENT_SECRET must be set together"))
	}
	if c.ProviderTimeout <= 0 || c.ProviderMaxResponseBytes <= 0 {
		errs = append(errs, errors.New("IDENTITY_PROVIDER_TIMEOUT and IDENTITY_PROVIDER_MAX_RESPONSE_BYTES must be positive"))
	}
	return errors.Join(errs...)
}
