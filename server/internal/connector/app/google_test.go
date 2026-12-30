package app_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Chezrush/AREA/server/internal/connector/app"
	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/connector/providers/google"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// googleTransport sends the token requests to the fake authorization server and
// answers the Gmail profile, which names the account.
type googleTransport struct{ fake *fakeProvider }

func (g googleTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Host == "gmail.googleapis.com" {
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(`{"emailAddress":"ada@example.com"}`))}, nil
	}
	target, err := url.Parse(g.fake.URL)
	if err != nil {
		return nil, err
	}
	clone := req.Clone(req.Context())
	clone.URL.Scheme, clone.URL.Host = target.Scheme, target.Host
	return g.fake.Client().Transport.RoundTrip(clone)
}

// newGoogleFixture is newFixture with the real manifest of Google.
func newGoogleFixture(t *testing.T) *fixture {
	t.Helper()
	f := newFixture(t)
	declared, err := catalog.OAuthProviders([]catalog.Module{{Manifest: google.Manifest, Account: google.Account}})
	if err != nil {
		t.Fatal(err)
	}
	env := map[string]string{"GOOGLE_CLIENT_ID": "id", "GOOGLE_CLIENT_SECRET": clientSecret}
	f.connections = app.New(f.store, f.envelope, &http.Client{Transport: googleTransport{f.provider}}, f.clock, declared,
		func(name string) string { return env[name] },
		app.Settings{RedirectURL: redirectURL, StateTTL: 10 * time.Minute, RefreshMargin: time.Minute, ProviderTimeout: 10 * time.Second},
		slog.New(slog.NewJSONHandler(&syncWriter{w: f.logs}, nil)))
	return f
}

func TestConnectingAGoogleAccount(t *testing.T) {
	f := newGoogleFixture(t)
	ctx := context.Background()
	query := f.start(t, "google")
	for name, want := range map[string]string{
		"access_type": "offline", "prompt": "consent", "code_challenge_method": "S256",
		"scope": "https://www.googleapis.com/auth/gmail.metadata https://www.googleapis.com/auth/calendar.events.owned " +
			"https://www.googleapis.com/auth/drive.metadata.readonly https://www.googleapis.com/auth/gmail.send https://www.googleapis.com/auth/spreadsheets",
	} {
		if got := query.Get(name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	_, err := f.connections.Complete(ctx, f.user, "never issued", "good-code", "")
	wantCode(t, err, apperr.ConnectionInvalidState)
	_, err = f.connections.Complete(ctx, f.user, query.Get("state"), "", "access_denied")
	wantCode(t, err, apperr.ConnectionConsentRefused)

	f.connect(t, "google")
	if c := f.list(t)[0]; c.ProviderID != "google" || c.AccountLabel != "ada@example.com" || f.provider.inBody != 1 {
		t.Errorf("connection: %+v, secret in body %d", c, f.provider.inBody)
	}

	// Google sends no new refresh token: the first one is kept.
	f.provider.set(func() { f.provider.omitRefresh = true })
	for range 2 {
		f.clock.Advance(2 * time.Hour)
		if _, err := f.connections.AccessToken(ctx, f.user, "google"); err != nil {
			t.Fatal(err)
		}
	}
	if used := f.provider.usedRefreshTokens(); len(used) != 2 || used[0] != used[1] {
		t.Errorf("refresh tokens used: %v", used)
	}

	// An expired or revoked refresh token.
	f.provider.set(func() { f.provider.status, f.provider.errorCode = http.StatusBadRequest, "invalid_grant" })
	f.clock.Advance(2 * time.Hour)
	_, err = f.connections.AccessToken(ctx, f.user, "google")
	wantCode(t, err, apperr.ConnectionNeedsReauth)
	for _, secret := range []string{"access-", "refresh-", clientSecret, "good-code"} {
		if strings.Contains(f.logs.String(), secret) {
			t.Errorf("the logs hold %q: %s", secret, f.logs)
		}
	}
}
