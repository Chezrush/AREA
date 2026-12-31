// Package federationtest is a fake sign-in provider served on the machine of the test, so that no
// test calls a real one.
package federationtest

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Chezrush/AREA/authkit/federation"
)

// ID is the identifier of the fake provider.
const ID = "fake"

// Provider is the fake provider. Its issuer is the URL of its server.
type Provider struct {
	server *httptest.Server
}

// New starts the server of the fake provider, closed at the end of the test.
func New(tb testing.TB) *Provider {
	tb.Helper()
	mux := http.NewServeMux()
	server := httptest.NewTLSServer(mux)
	tb.Cleanup(server.Close)
	mux.HandleFunc("GET /.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(federation.Metadata{
			Issuer:                server.URL,
			AuthorizationEndpoint: server.URL + "/authorize",
			TokenEndpoint:         server.URL + "/token",
			JWKSURI:               server.URL + "/keys",
		})
	})
	return &Provider{server: server}
}

// HTTPClient trusts the certificate of the server. It reaches the loopback address, which the
// outbound client of the server refuses.
func (p *Provider) HTTPClient() *http.Client { return p.server.Client() }

// ID implements federation.Provider.
func (p *Provider) ID() string { return ID }

// Validate implements federation.Provider.
func (p *Provider) Validate() error { return p.Client().Validate() }

// Client implements federation.Provider.
func (p *Provider) Client() federation.Client {
	return federation.Client{ID: "fake-client", Secret: federation.NewSecret("fake-secret"), Scopes: []string{"openid"}}
}

// Discover implements federation.Provider.
func (p *Provider) Discover(ctx context.Context, client *http.Client) (federation.Metadata, error) {
	return federation.FetchMetadata(ctx, client, p.server.URL+"/.well-known/openid-configuration")
}

// Issuer implements federation.Provider.
func (p *Provider) Issuer(metadata federation.Metadata, claims federation.Claims) (string, error) {
	if claims.Issuer == "" || claims.Issuer != metadata.Issuer {
		return "", federation.ErrIssuer
	}
	return metadata.Issuer, nil
}
