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
	"github.com/Chezrush/AREA/server/internal/connector/providers/twitch"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// twitchTransport answers what Twitch does not answer as RFC 6749 says, and
// sends the other token requests to the fake authorization server.
type twitchTransport struct {
	fake *fakeProvider
	// refusal is the status and the body of the next refreshes.
	status int
	body   string
}

func (t *twitchTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	answer := func(status int, body string) (*http.Response, error) {
		return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body))}, nil
	}
	if req.URL.Path == "/oauth2/validate" {
		return answer(http.StatusOK, `{"client_id":"id","login":"ada","user_id":"42"}`)
	}
	if t.status != 0 {
		return answer(t.status, t.body)
	}
	target, err := url.Parse(t.fake.URL)
	if err != nil {
		return nil, err
	}
	clone := req.Clone(req.Context())
	clone.URL.Scheme, clone.URL.Host, clone.URL.Path = target.Scheme, target.Host, "/token"
	return t.fake.Client().Transport.RoundTrip(clone)
}

// newTwitchFixture is newFixture with the real manifest of Twitch.
func newTwitchFixture(t *testing.T) (*fixture, *twitchTransport) {
	t.Helper()
	f := newFixture(t)
	declared, err := catalog.OAuthProviders([]catalog.Module{{Manifest: twitch.Manifest, Account: twitch.Account}})
	if err != nil {
		t.Fatal(err)
	}
	transport := &twitchTransport{fake: f.provider}
	env := map[string]string{"TWITCH_CLIENT_ID": "id", "TWITCH_CLIENT_SECRET": clientSecret}
	f.connections = app.New(f.store, f.envelope, &http.Client{Transport: transport}, f.clock, declared,
		func(name string) string { return env[name] },
		app.Settings{RedirectURL: redirectURL, StateTTL: 10 * time.Minute, RefreshMargin: time.Minute, ProviderTimeout: 10 * time.Second},
		slog.New(slog.NewJSONHandler(&syncWriter{w: f.logs}, nil)))
	return f, transport
}

// noVerifier is the challenge that the fake authorization server computes when
// no verifier is sent: the SHA-256 of nothing.
const noVerifier = "47DEQpj8HBSa-_TImW-5JCeuQeRkm5NMpJWZG3hSuFU"

// connectTwitch is connect for a provider without PKCE.
func connectTwitch(t *testing.T, f *fixture) {
	t.Helper()
	query := f.start(t, "twitch")
	f.provider.set(func() { f.provider.challenge = noVerifier })
	if _, err := f.connections.Complete(context.Background(), f.user, query.Get("state"), "good-code", ""); err != nil {
		t.Fatalf("Complete(): %v", err)
	}
}

func TestConnectingATwitchAccount(t *testing.T) {
	f, _ := newTwitchFixture(t)
	ctx := context.Background()
	query := f.start(t, "twitch")
	if query.Get("scope") == "" || query.Has("code_challenge") {
		t.Errorf("authorization request: %v", query)
	}
	_, err := f.connections.Complete(ctx, f.user, "never issued", "good-code", "")
	wantCode(t, err, apperr.ConnectionInvalidState)
	_, err = f.connections.Complete(ctx, f.user, query.Get("state"), "", "access_denied")
	wantCode(t, err, apperr.ConnectionConsentRefused)

	connectTwitch(t, f)
	if c := f.list(t)[0]; c.ProviderID != "twitch" || c.AccountLabel != "ada" || f.provider.inBody != 1 {
		t.Errorf("connection: %+v, secret in body %d", c, f.provider.inBody)
	}
	f.clock.Advance(2 * time.Hour)
	if token, err := f.connections.AccessToken(ctx, f.user, "twitch"); err != nil || token != "access-2" {
		t.Errorf("AccessToken() after the expiry = %q, %v", token, err)
	}
	for _, secret := range []string{"access-", "refresh-", clientSecret, "good-code"} {
		if strings.Contains(f.logs.String(), secret) {
			t.Errorf("the logs hold %q: %s", secret, f.logs)
		}
	}
}

func TestATwitchRefreshTokenThatIsNoLongerValid(t *testing.T) {
	for name, test := range map[string]struct {
		status int
		body   string
		want   apperr.Code
	}{
		"invalid":             {http.StatusBadRequest, `{"error":"Bad Request","status":400,"message":"Invalid refresh token"}`, apperr.ConnectionNeedsReauth},
		"revoked":             {http.StatusUnauthorized, `{"error":"Unauthorized","status":401,"message":"revoked"}`, apperr.ConnectionNeedsReauth},
		"revoked, no name":    {http.StatusUnauthorized, `{"status":401,"message":"revoked"}`, apperr.ConnectionNeedsReauth},
		"wrong client id":     {http.StatusBadRequest, `{"status":400,"message":"invalid client"}`, apperr.ProviderUnavailable},
		"wrong client secret": {http.StatusForbidden, `{"status":403,"message":"invalid client secret"}`, apperr.ProviderUnavailable},
		"invalid_client":      {http.StatusUnauthorized, `{"error":"invalid_client"}`, apperr.ProviderUnavailable},
		"outage":              {http.StatusServiceUnavailable, ``, apperr.ProviderUnavailable},
	} {
		t.Run(name, func(t *testing.T) {
			f, transport := newTwitchFixture(t)
			connectTwitch(t, f)
			transport.status, transport.body = test.status, test.body
			f.clock.Advance(2 * time.Hour)
			_, err := f.connections.AccessToken(context.Background(), f.user, "twitch")
			wantCode(t, err, test.want)
		})
	}
}
