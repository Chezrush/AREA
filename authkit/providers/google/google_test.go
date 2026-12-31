package google_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/Chezrush/AREA/authkit/federation"
	"github.com/Chezrush/AREA/authkit/providers/google"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// client answers every request with a discovery document, without any network.
func client(t *testing.T, issuer string) *http.Client {
	t.Helper()
	return &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		if got := r.URL.String(); got != "https://accounts.google.com/.well-known/openid-configuration" {
			t.Errorf("request to %s", got)
		}
		body := `{"issuer":"` + issuer + `","authorization_endpoint":"https://accounts.google.com/o/oauth2/v2/auth",` +
			`"token_endpoint":"https://oauth2.googleapis.com/token","jwks_uri":"https://www.googleapis.com/oauth2/v3/certs"}`
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
}

func TestDiscover(t *testing.T) {
	provider := google.New("id", federation.NewSecret("secret"))
	metadata, err := provider.Discover(context.Background(), client(t, "https://accounts.google.com"))
	if err != nil {
		t.Fatal(err)
	}
	if metadata.TokenEndpoint != "https://oauth2.googleapis.com/token" {
		t.Fatalf("metadata = %+v", metadata)
	}
	if _, err := provider.Discover(context.Background(), client(t, "https://evil.example")); !errors.Is(err, federation.ErrIssuer) {
		t.Fatalf("Discover(another issuer) = %v", err)
	}
	failing := &http.Client{Transport: transport(func(*http.Request) (*http.Response, error) { return nil, io.ErrUnexpectedEOF })}
	if _, err := provider.Discover(context.Background(), failing); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("Discover(failing) = %v", err)
	}
}

func TestIssuer(t *testing.T) {
	provider := google.New("id", federation.NewSecret("secret"))
	for _, iss := range []string{"https://accounts.google.com", "accounts.google.com"} {
		got, err := provider.Issuer(federation.Metadata{}, federation.Claims{Issuer: iss})
		if err != nil || got != "https://accounts.google.com" {
			t.Errorf("Issuer(%q) = %q, %v", iss, got, err)
		}
	}
	for _, iss := range []string{"", "http://accounts.google.com", "https://accounts.google.com.evil.example"} {
		if _, err := provider.Issuer(federation.Metadata{}, federation.Claims{Issuer: iss}); !errors.Is(err, federation.ErrIssuer) {
			t.Errorf("Issuer(%q) = %v", iss, err)
		}
	}
}

func TestRegistration(t *testing.T) {
	provider := google.New("id", federation.NewSecret("secret"))
	if err := provider.Validate(); err != nil {
		t.Fatal(err)
	}
	if got := provider.Client(); got.ID != "id" || got.Secret.Reveal() != "secret" || !slices.Contains(got.Scopes, "openid") {
		t.Fatalf("Client() = %+v", got)
	}
}
