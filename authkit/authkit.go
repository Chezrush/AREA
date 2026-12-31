package authkit

import (
	"fmt"
	"net/http"

	"github.com/Chezrush/AREA/authkit/federation"
)

// Provider is an external sign-in provider, such as google.New returns.
type Provider = federation.Provider

// Config is what the server gives the library.
type Config struct {
	// Providers are the sign-in providers that are configured, and only those.
	Providers []Provider
	// HTTPClient calls the providers. It is required: nothing falls back to the default client.
	HTTPClient *http.Client
}

// Library is the identity library, ready to use.
type Library struct {
	// Federation holds the sign-in providers.
	Federation *federation.Registry
}

// New checks config and returns the library. It calls no provider.
func New(config Config) (*Library, error) {
	registry, err := federation.NewRegistry(config.HTTPClient, config.Providers...)
	if err != nil {
		return nil, fmt.Errorf("authkit: %w", err)
	}
	return &Library{Federation: registry}, nil
}
