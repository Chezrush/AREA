package federation_test

import (
	"context"
	"errors"
	"go/parser"
	"go/token"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Chezrush/AREA/authkit"
	"github.com/Chezrush/AREA/authkit/federation"
	"github.com/Chezrush/AREA/authkit/federation/federationtest"
	"github.com/Chezrush/AREA/authkit/providers/google"
)

func TestOnlyTheConfiguredProvidersAreListed(t *testing.T) {
	fake := federationtest.New(t)
	for name, tc := range map[string]struct {
		providers []authkit.Provider
		want      []string
	}{
		"none": {want: []string{}},
		"one":  {providers: []authkit.Provider{fake}, want: []string{"fake"}},
		"two, in order": {
			providers: []authkit.Provider{google.New("id", federation.NewSecret("s")), fake},
			want:      []string{"google", "fake"},
		},
	} {
		library, err := authkit.New(authkit.Config{Providers: tc.providers, HTTPClient: fake.HTTPClient()})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got := library.Federation.IDs(); !slices.Equal(got, tc.want) {
			t.Errorf("%s: IDs() = %v, want %v", name, got, tc.want)
		}
		if _, ok := library.Federation.Provider("microsoft"); ok {
			t.Errorf("%s: microsoft is not configured", name)
		}
		if _, err := library.Federation.Discover(context.Background(), "microsoft"); !errors.Is(err, federation.ErrUnknownProvider) {
			t.Errorf("%s: Discover(microsoft) = %v", name, err)
		}
	}
}

func TestNewRefuses(t *testing.T) {
	fake := federationtest.New(t)
	for name, config := range map[string]authkit.Config{
		"no client":    {},
		"nil provider": {HTTPClient: fake.HTTPClient(), Providers: []authkit.Provider{nil}},
		"twice":        {HTTPClient: fake.HTTPClient(), Providers: []authkit.Provider{fake, fake}},
		"no secret":    {HTTPClient: fake.HTTPClient(), Providers: []authkit.Provider{google.New("id", federation.Secret{})}},
		"no client ID": {HTTPClient: fake.HTTPClient(), Providers: []authkit.Provider{google.New("", federation.NewSecret("s3cr3t"))}},
	} {
		if _, err := authkit.New(config); err == nil {
			t.Errorf("%s: accepted", name)
		} else if strings.Contains(err.Error(), "s3cr3t") {
			t.Errorf("%s: the error holds the secret: %v", name, err)
		}
	}
}

func TestDiscoverTheFakeProvider(t *testing.T) {
	fake := federationtest.New(t)
	registry, err := federation.NewRegistry(fake.HTTPClient(), fake)
	if err != nil {
		t.Fatal(err)
	}
	metadata, err := registry.Discover(context.Background(), federationtest.ID)
	if err != nil {
		t.Fatal(err)
	}
	if issuer, err := fake.Issuer(metadata, federation.Claims{Issuer: metadata.Issuer}); err != nil || issuer != metadata.Issuer {
		t.Fatalf("Issuer() = %q, %v", issuer, err)
	}
	if _, err := fake.Issuer(metadata, federation.Claims{Issuer: "https://other.example"}); !errors.Is(err, federation.ErrIssuer) {
		t.Fatalf("Issuer(other) = %v", err)
	}
}

func TestFetchMetadataRefuses(t *testing.T) {
	const valid = `"authorization_endpoint":"https://a.example/a","token_endpoint":"https://a.example/t"`
	for name, tc := range map[string]struct {
		status int
		body   string
	}{
		"error status": {status: http.StatusInternalServerError, body: "{}"},
		"redirect":     {status: http.StatusFound, body: "{}"},
		"not JSON":     {status: http.StatusOK, body: "<html>"},
		"no issuer":    {status: http.StatusOK, body: `{` + valid + `,"jwks_uri":"https://a.example/k"}`},
		"no key set":   {status: http.StatusOK, body: `{"issuer":"https://a.example",` + valid + `}`},
		"plain http":   {status: http.StatusOK, body: `{"issuer":"https://a.example",` + valid + `,"jwks_uri":"http://a.example/k"}`},
	} {
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(tc.status)
			_, _ = w.Write([]byte(tc.body))
		}))
		if _, err := federation.FetchMetadata(context.Background(), server.Client(), server.URL); err == nil {
			t.Errorf("%s: accepted", name)
		}
		server.Close()
	}
	if _, err := federation.FetchMetadata(context.Background(), &http.Client{}, "://"); err == nil {
		t.Error("a malformed address: accepted")
	}
}

// An identity is linked to an account only by its owner, signed in (ADR 0027). Sign-in cannot
// look an account up by e-mail address: it does not import the accounts at all.
func TestSignInDoesNotReachTheAccounts(t *testing.T) {
	files, err := filepath.Glob("../providers/*/*.go")
	if err != nil {
		t.Fatal(err)
	}
	own, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range append(files, own...) {
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, spec := range file.Imports {
			imported, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(imported, "authkit/storage") || strings.HasSuffix(imported, "authkit/password") {
				t.Errorf("%s imports %s", path, imported)
			}
		}
	}
	if len(files) == 0 || len(own) == 0 {
		t.Fatal("no Go file read")
	}
}
