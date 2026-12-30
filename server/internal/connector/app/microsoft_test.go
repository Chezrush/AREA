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
	"github.com/Chezrush/AREA/server/internal/connector/providers/microsoft"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// microsoftTransport sends the token requests to the fake authorization server
// and answers the profile, which names the account.
type microsoftTransport struct{ fake *fakeProvider }

func (m microsoftTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Host == "graph.microsoft.com" {
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(`{"id":"42","mail":"ada@example.com"}`))}, nil
	}
	target, err := url.Parse(m.fake.URL)
	if err != nil {
		return nil, err
	}
	clone := req.Clone(req.Context())
	clone.URL.Scheme, clone.URL.Host, clone.URL.Path = target.Scheme, target.Host, "/token"
	return m.fake.Client().Transport.RoundTrip(clone)
}

// newMicrosoftFixture is newFixture with the real manifest of Microsoft.
func newMicrosoftFixture(t *testing.T) *fixture {
	t.Helper()
	f := newFixture(t)
	declared, err := catalog.OAuthProviders([]catalog.Module{{Manifest: microsoft.Manifest, Account: microsoft.Account}})
	if err != nil {
		t.Fatal(err)
	}
	env := map[string]string{"MICROSOFT_CLIENT_ID": "id", "MICROSOFT_CLIENT_SECRET": clientSecret}
	f.connections = app.New(f.store, f.envelope, &http.Client{Transport: microsoftTransport{f.provider}}, f.clock, declared,
		func(name string) string { return env[name] },
		app.Settings{RedirectURL: redirectURL, StateTTL: 10 * time.Minute, RefreshMargin: time.Minute, ProviderTimeout: 10 * time.Second},
		slog.New(slog.NewJSONHandler(&syncWriter{w: f.logs}, nil)))
	return f
}

func TestConnectingAMicrosoftAccount(t *testing.T) {
	f := newMicrosoftFixture(t)
	ctx := context.Background()
	query := f.start(t, "microsoft")
	if query.Get("prompt") != "select_account" || query.Get("code_challenge_method") != "S256" ||
		!strings.HasPrefix(query.Get("scope"), "offline_access User.Read ") {
		t.Errorf("authorization request: %v", query)
	}
	_, err := f.connections.Complete(ctx, f.user, "never issued", "good-code", "")
	wantCode(t, err, apperr.ConnectionInvalidState)
	_, err = f.connections.Complete(ctx, f.user, query.Get("state"), "", "access_denied")
	wantCode(t, err, apperr.ConnectionConsentRefused)

	f.connect(t, "microsoft")
	if c := f.list(t)[0]; c.ProviderID != "microsoft" || c.AccountLabel != "ada@example.com" || f.provider.inBody != 1 {
		t.Errorf("connection: %+v, secret in body %d", c, f.provider.inBody)
	}

	// Microsoft gives a new refresh token each time: the last one is used.
	for range 2 {
		f.clock.Advance(2 * time.Hour)
		if _, err := f.connections.AccessToken(ctx, f.user, "microsoft"); err != nil {
			t.Fatal(err)
		}
	}
	if used := f.provider.usedRefreshTokens(); len(used) != 2 || used[0] == used[1] {
		t.Errorf("refresh tokens used: %v", used)
	}
	for _, secret := range []string{"access-", "refresh-", clientSecret, "good-code"} {
		if strings.Contains(f.logs.String(), secret) {
			t.Errorf("the logs hold %q: %s", secret, f.logs)
		}
	}
}

func TestAMicrosoftRefreshThatNeedsTheUser(t *testing.T) {
	for _, code := range []string{"invalid_grant", "interaction_required"} {
		t.Run(code, func(t *testing.T) {
			f := newMicrosoftFixture(t)
			f.connect(t, "microsoft")
			f.provider.set(func() { f.provider.status, f.provider.errorCode = http.StatusBadRequest, code })
			f.clock.Advance(2 * time.Hour)
			_, err := f.connections.AccessToken(context.Background(), f.user, "microsoft")
			wantCode(t, err, apperr.ConnectionNeedsReauth)
		})
	}
}
