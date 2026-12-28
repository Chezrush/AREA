// Package google declares sign-in with Google.
//
// https://developers.google.com/identity/openid-connect/openid-connect
package google

import (
	"context"
	"fmt"
	"net/http"

	"github.com/Chezrush/AREA/authkit/federation"
)

const (
	issuer = "https://accounts.google.com"
	// Google documents both forms of the "iss" claim.
	shortIssuer  = "accounts.google.com"
	discoveryURL = issuer + "/.well-known/openid-configuration"
)

// Provider is sign-in with Google.
type Provider struct {
	id     string
	secret federation.Secret
}

// New returns the provider for the OAuth client that AREA registered at Google.
func New(clientID string, secret federation.Secret) *Provider {
	return &Provider{id: clientID, secret: secret}
}

// ID implements federation.Provider.
func (p *Provider) ID() string { return "google" }

// Validate implements federation.Provider.
func (p *Provider) Validate() error { return p.Client().Validate() }

// Client implements federation.Provider.
func (p *Provider) Client() federation.Client {
	return federation.Client{ID: p.id, Secret: p.secret, Scopes: []string{"openid", "email", "profile"}}
}

// Discover implements federation.Provider.
func (p *Provider) Discover(ctx context.Context, client *http.Client) (federation.Metadata, error) {
	metadata, err := federation.FetchMetadata(ctx, client, discoveryURL)
	if err != nil {
		return federation.Metadata{}, err
	}
	if metadata.Issuer != issuer {
		return federation.Metadata{}, fmt.Errorf("discovery: %w", federation.ErrIssuer)
	}
	return metadata, nil
}

// Issuer implements federation.Provider. The identity is always stored under the https form.
func (p *Provider) Issuer(_ federation.Metadata, claims federation.Claims) (string, error) {
	if claims.Issuer != issuer && claims.Issuer != shortIssuer {
		return "", federation.ErrIssuer
	}
	return issuer, nil
}
