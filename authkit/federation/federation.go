// Package federation is sign-in with an external OpenID Connect provider (ADR 0027): what a
// provider declares, and the registry of the configured ones. The flows are written once, on
// these types; a provider holds only what differs from one to the other.
//
// An external identity is named by its issuer and its "sub" claim, never by its e-mail address.
// This package imports neither the accounts nor their storage: nothing here can link an identity
// to an account.
package federation

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
)

// ErrIssuer is the error of claims whose issuer, or tenant, the provider does not accept.
var ErrIssuer = errors.New("federation: the issuer is not the one of the provider")

// ErrUnknownProvider is the error of a provider that is not configured.
var ErrUnknownProvider = errors.New("federation: unknown provider")

// Client is the registration of AREA at a provider.
type Client struct {
	ID     string
	Secret Secret
	// Scopes are the ones of a sign-in, "openid" among them.
	Scopes []string
}

// Claims are the claims of an ID token that name who issued it.
type Claims struct {
	Issuer string // "iss"
	Tenant string // "tid", which only Microsoft sends
}

// Provider is an OpenID Connect provider. Its errors never hold the client secret.
type Provider interface {
	// ID names the provider in the API and in the configuration, such as "google".
	ID() string
	// Validate refuses a registration that no sign-in can work with.
	Validate() error
	// Client returns the registration.
	Client() Client
	// Discover reads and checks the discovery document of the provider.
	Discover(ctx context.Context, client *http.Client) (Metadata, error)
	// Issuer checks the claims of a token whose signature is verified, against the metadata of
	// Discover, and returns the issuer under which the identity is stored.
	Issuer(metadata Metadata, claims Claims) (string, error)
}

// Registry holds the configured providers.
type Registry struct {
	client    *http.Client
	providers []Provider
}

// NewRegistry validates the providers and keeps them in the given order. client makes every call
// to them.
func NewRegistry(client *http.Client, providers ...Provider) (*Registry, error) {
	if client == nil {
		return nil, errors.New("federation: an HTTP client is required")
	}
	registry := &Registry{client: client}
	for _, provider := range providers {
		if provider == nil {
			return nil, errors.New("federation: a provider is nil")
		}
		if err := provider.Validate(); err != nil {
			return nil, fmt.Errorf("federation: provider %q: %w", provider.ID(), err)
		}
		if _, ok := registry.Provider(provider.ID()); ok {
			return nil, fmt.Errorf("federation: provider %q is configured twice", provider.ID())
		}
		registry.providers = append(registry.providers, provider)
	}
	return registry, nil
}

// IDs lists the configured providers.
func (r *Registry) IDs() []string {
	ids := make([]string, len(r.providers))
	for i, provider := range r.providers {
		ids[i] = provider.ID()
	}
	return ids
}

// Provider returns the configured provider named id.
func (r *Registry) Provider(id string) (Provider, bool) {
	i := slices.IndexFunc(r.providers, func(p Provider) bool { return p.ID() == id })
	if i < 0 {
		return nil, false
	}
	return r.providers[i], true
}

// Discover reads the metadata of the provider named id.
func (r *Registry) Discover(ctx context.Context, id string) (Metadata, error) {
	provider, ok := r.Provider(id)
	if !ok {
		return Metadata{}, ErrUnknownProvider
	}
	metadata, err := provider.Discover(ctx, r.client)
	if err != nil {
		return Metadata{}, fmt.Errorf("federation: provider %q: %w", id, err)
	}
	return metadata, nil
}

// Validate refuses a registration without an identifier or a secret. Providers call it.
func (c Client) Validate() error {
	if c.ID == "" {
		return errors.New("the client ID is missing")
	}
	if c.Secret.IsZero() {
		return errors.New("the client secret is missing")
	}
	return nil
}
