// Package app_test runs the authorization flow against a fake provider and a
// real PostgreSQL.
package app_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/Chezrush/AREA/server/internal/connector/aad"
	"github.com/Chezrush/AREA/server/internal/connector/app"
	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/connector/store"
	"github.com/Chezrush/AREA/server/internal/connector/store/migrations"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
	"github.com/Chezrush/AREA/server/internal/platform/crypto"
	"github.com/Chezrush/AREA/server/internal/platform/pgtest"
)

const (
	redirectURL  = "http://localhost:8080/api/v1/oauth/callback"
	clientSecret = "client-secret-value"
	appLink      = "area://services"
	webhookURL   = "https://hooks.example/webhook-secret-value"
)

// fakeProvider is an authorization server: it gives numbered tokens and checks
// what a real one would check.
type fakeProvider struct {
	*httptest.Server
	mu sync.Mutex
	// challenge is the code_challenge of the last authorization.
	challenge string
	// refusal is the status and error code of the next token requests.
	status    int
	errorCode string
	// retryAfter is the header of the refusals; empty omits it.
	retryAfter string
	// lifetime is the expires_in of the tokens; 0 omits it.
	lifetime int
	// omitRefresh leaves refresh_token out of the answers to a refresh.
	omitRefresh bool
	// withoutRefresh gives no refresh token at all.
	withoutRefresh bool
	// onRefresh runs before the answer to a refresh, without holding mu.
	onRefresh func(*http.Request)
	issued    int
	refreshes []string
	// webhook is the field of an authorization answer that holds the secret.
	webhook any
	// requests counts the calls to the token endpoint, and inBody how many sent
	// the client secret in their body.
	requests int
	inBody   int
}

func newFakeProvider(t *testing.T) *fakeProvider {
	t.Helper()
	f := &fakeProvider{lifetime: 3600, webhook: webhookURL}
	f.Server = httptest.NewTLSServer(http.HandlerFunc(f.token))
	t.Cleanup(f.Close)
	return f
}

func (f *fakeProvider) token(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests++
	w.Header().Set("Content-Type", "application/json")
	refuse := func(status int, code string) {
		if f.retryAfter != "" {
			w.Header().Set("Retry-After", f.retryAfter)
		}
		w.WriteHeader(status)
		// A real answer may repeat what was sent: it must not reach the logs.
		_ = json.NewEncoder(w).Encode(map[string]string{"error": code, "error_description": r.PostForm.Encode()})
	}
	if err := r.ParseForm(); err != nil || r.URL.Path != "/token" {
		refuse(http.StatusBadRequest, "invalid_request")
		return
	}
	if r.PostForm.Has("client_secret") {
		f.inBody++
	}
	if _, secret, ok := r.BasicAuth(); (!ok || secret != clientSecret) && r.PostForm.Get("client_secret") != clientSecret {
		refuse(http.StatusUnauthorized, "invalid_client")
		return
	}
	if f.status != 0 {
		refuse(f.status, f.errorCode)
		return
	}
	switch r.PostForm.Get("grant_type") {
	case "authorization_code":
		sum := sha256.Sum256([]byte(r.PostForm.Get("code_verifier")))
		if r.PostForm.Get("code") != "good-code" || r.PostForm.Get("redirect_uri") != redirectURL ||
			base64.RawURLEncoding.EncodeToString(sum[:]) != f.challenge {
			refuse(http.StatusBadRequest, "invalid_grant")
			return
		}
	case "refresh_token":
		f.refreshes = append(f.refreshes, r.PostForm.Get("refresh_token"))
		if hook := f.onRefresh; hook != nil {
			f.mu.Unlock()
			hook(r)
			f.mu.Lock()
		}
	default:
		refuse(http.StatusBadRequest, "unsupported_grant_type")
		return
	}
	f.issued++
	answer := map[string]any{"token_type": "Bearer", "access_token": "access-" + strconv.Itoa(f.issued), "scope": "read,write"}
	if f.lifetime > 0 {
		answer["expires_in"] = f.lifetime
	}
	if !f.withoutRefresh && (r.PostForm.Get("grant_type") == "authorization_code" || !f.omitRefresh) {
		answer["refresh_token"] = "refresh-" + strconv.Itoa(f.issued)
	}
	if r.PostForm.Get("grant_type") == "authorization_code" {
		answer["webhook"] = f.webhook
	}
	_ = json.NewEncoder(w).Encode(answer)
}

func (f *fakeProvider) set(change func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	change()
}

func (f *fakeProvider) usedRefreshTokens() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.refreshes)
}

// manifest is all that a new provider declares: the flow has no code of its own
// for it.
func (f *fakeProvider) manifest(id string) []byte {
	return []byte(`
id: ` + id + `
manifest_version: 1
name: { en: Fake, fr: Factice }
category: dev
display: { mark: Fk, color: cassis }
permissions:
  - { scope: read, description: { en: Read, fr: Lire } }
  - { scope: write, description: { en: Write, fr: Écrire } }
auth:
  type: oauth2
  authorize_url: ` + f.URL + `/authorize
  token_url: ` + f.URL + `/token
  pkce: true
  scopes: [read, write]
  authorize_params: { access_type: offline }
  client_id_env: ` + strings.ToUpper(id) + `_CLIENT_ID
  client_secret_env: ` + strings.ToUpper(id) + `_CLIENT_SECRET
reactions:
  - id: ping
    description: { en: Ping, fr: Ping }
    side_effect: false
    params: { type: object }
`)
}

type fixture struct {
	connections *app.Connections
	provider    *fakeProvider
	clock       *clock.Fake
	pool        *pgxpool.Pool
	logs        *bytes.Buffer
	user        uuid.UUID
	store       *store.Store
	envelope    *crypto.Envelope
	// account is the third-party account that the next authorization connects.
	account string
	// replica returns the use cases of another process on the same database.
	replica func(data *store.Store, timeout time.Duration) *app.Connections
	// secretReads counts the calls to Module.Secret.
	secretReads atomic.Int32
	// revoked holds what Module.Revoke of "fake" was given; revokeErr is its answer.
	revoked   []catalog.Revocation
	revokeErr error
	// onRevoke runs during the revocation.
	onRevoke func()
}

// newFixture registers the providers "fake" and "other" with a client
// registration, and "unregistered" without one. "other" takes the client
// credentials in the body.
func newFixture(t *testing.T) *fixture {
	t.Helper()
	pool := pgtest.NewPool(t)
	sqlDB := stdlib.OpenDBFromPool(pool)
	t.Cleanup(func() { _ = sqlDB.Close() })
	p, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations.FS)
	if err != nil {
		t.Fatalf("goose: %v", err)
	}
	if _, err := p.Up(context.Background()); err != nil {
		t.Fatalf("up: %v", err)
	}
	envelope, err := crypto.NewEnvelope(bytes.Repeat([]byte{7}, crypto.KeySize))
	if err != nil {
		t.Fatal(err)
	}
	f := &fixture{
		provider: newFakeProvider(t),
		clock:    clock.NewFake(time.Now()),
		pool:     pool,
		logs:     &bytes.Buffer{},
		user:     uuid.NewV7(),
		envelope: envelope,
		store:    store.New(pool, 5*time.Second),
		account:  "42",
		onRevoke: func() {},
	}
	account := func(_ context.Context, _ *http.Client, accessToken string) (catalog.Account, error) {
		return catalog.Account{ID: f.account, Label: "octocat of " + accessToken}, nil
	}
	declared, err := catalog.OAuthProviders([]catalog.Module{
		{Manifest: f.provider.manifest("fake"), Account: account, Secret: func(extra func(string) any) (string, error) {
			f.secretReads.Add(1)
			return webhookSecret(extra)
		}, Revoke: func(ctx context.Context, access catalog.Revocation) error {
			f.onRevoke()
			if _, bounded := ctx.Deadline(); !bounded || ctx.Err() != nil {
				return errors.New("a revocation needs a live context with a deadline")
			}
			f.revoked = append(f.revoked, access)
			return f.revokeErr
		}},
		{Manifest: bytes.Replace(f.provider.manifest("other"), []byte("  pkce: true"), []byte("  pkce: true\n  client_auth: body"), 1)},
		{Manifest: f.provider.manifest("unregistered")},
	})
	if err != nil {
		t.Fatal(err)
	}
	env := map[string]string{
		"FAKE_CLIENT_ID": "id", "FAKE_CLIENT_SECRET": clientSecret,
		"OTHER_CLIENT_ID": "id", "OTHER_CLIENT_SECRET": clientSecret,
	}
	logger := slog.New(slog.NewJSONHandler(&syncWriter{w: f.logs}, nil))
	f.replica = func(data *store.Store, timeout time.Duration) *app.Connections {
		return app.New(data, envelope, f.provider.Client(), f.clock, declared,
			func(name string) string { return env[name] },
			app.Settings{RedirectURL: redirectURL, ReturnURLs: []string{appLink, "area-preview://services"}, StateTTL: 10 * time.Minute, RefreshMargin: time.Minute, ProviderTimeout: timeout, RevokeTimeout: time.Second},
			logger)
	}
	f.connections = f.replica(f.store, 10*time.Second)
	return f
}

func webhookSecret(extra func(string) any) (string, error) {
	url, ok := extra("webhook").(string)
	if !ok {
		return "", errors.New("no webhook in " + fmt.Sprint(extra("webhook")))
	}
	return url, nil
}

type syncWriter struct {
	mu sync.Mutex
	w  *bytes.Buffer
}

func (s *syncWriter) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.w.Write(p)
}

// start begins a flow and returns the query of the authorization URL.
func (f *fixture) start(t *testing.T, providerID string) url.Values {
	t.Helper()
	return f.startFrom(t, providerID, app.Return{})
}

func (f *fixture) startFrom(t *testing.T, providerID string, back app.Return) url.Values {
	t.Helper()
	address, err := f.connections.Start(context.Background(), f.user, providerID, back)
	if err != nil {
		t.Fatalf("Start(): %v", err)
	}
	u, err := url.Parse(address)
	if err != nil {
		t.Fatal(err)
	}
	f.provider.set(func() { f.provider.challenge = u.Query().Get("code_challenge") })
	return u.Query()
}

func (f *fixture) connect(t *testing.T, providerID string) {
	t.Helper()
	query := f.start(t, providerID)
	if _, err := f.connections.Complete(context.Background(), f.user, query.Get("state"), "good-code", ""); err != nil {
		t.Fatalf("Complete(): %v", err)
	}
}

func (f *fixture) list(t *testing.T) []app.Connection {
	t.Helper()
	connections, _, err := f.connections.List(context.Background(), f.user, "", 0, "")
	if err != nil {
		t.Fatalf("List(): %v", err)
	}
	return connections
}

func (f *fixture) token(t *testing.T) string {
	t.Helper()
	token, err := f.connections.AccessToken(context.Background(), f.user, "fake")
	if err != nil {
		t.Fatalf("AccessToken(): %v", err)
	}
	return token
}

func wantCode(t *testing.T, err error, code apperr.Code) {
	t.Helper()
	var got *apperr.Error
	if !errors.As(err, &got) || got.Code != code {
		t.Fatalf("error = %v, want the code %s", err, code)
	}
}

func TestConnectingAProvider(t *testing.T) {
	f := newFixture(t)
	query := f.start(t, "fake")
	for name, want := range map[string]string{
		"response_type": "code", "client_id": "id", "redirect_uri": redirectURL, "scope": "read write",
		"code_challenge_method": "S256", "access_type": "offline",
	} {
		if got := query.Get(name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	if len(query.Get("state")) < 32 || query.Get("code_challenge") == "" || query.Has("code_verifier") {
		t.Errorf("authorization query: %v", query)
	}

	providerID, err := f.connections.Complete(context.Background(), f.user, query.Get("state"), "good-code", "")
	if err != nil || providerID != "fake" {
		t.Fatalf("Complete() = %q, %v", providerID, err)
	}
	connections := f.list(t)
	if len(connections) != 1 {
		t.Fatalf("connections: %+v", connections)
	}
	c := connections[0]
	if c.ProviderID != "fake" || c.Status != app.StatusConnected || c.AccountID != "42" ||
		c.AccountLabel != "octocat of access-1" || !slices.Equal(c.Scopes, []string{"read", "write"}) {
		t.Errorf("connection: %+v", c)
	}
	if token := f.token(t); token != "access-1" {
		t.Errorf("token %q", token)
	}
	if used := f.provider.usedRefreshTokens(); len(used) != 0 {
		t.Errorf("a fresh token was refreshed: %v", used)
	}
}

func TestInvalidStates(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	complete := func(user uuid.UUID, state string) error {
		_, err := f.connections.Complete(ctx, user, state, "good-code", "")
		return err
	}
	wantCode(t, complete(f.user, ""), apperr.ConnectionInvalidState)
	wantCode(t, complete(f.user, "never issued"), apperr.ConnectionInvalidState)

	state := f.start(t, "fake").Get("state")
	wantCode(t, complete(uuid.NewV7(), state), apperr.ConnectionInvalidState)
	if err := complete(f.user, state); err != nil {
		t.Fatalf("the owner after another user: %v", err)
	}
	wantCode(t, complete(f.user, state), apperr.ConnectionInvalidState)

	state = f.start(t, "fake").Get("state")
	f.clock.Advance(10 * time.Minute)
	wantCode(t, complete(f.user, state), apperr.ConnectionInvalidState)

	// Starting a flow removes the abandoned ones.
	f.start(t, "fake")
	var pending int
	if err := f.pool.QueryRow(ctx, `SELECT count(*) FROM oauth_states`).Scan(&pending); err != nil || pending != 1 {
		t.Fatalf("pending states = %d, %v", pending, err)
	}
}

func TestRefusedAuthorizations(t *testing.T) {
	for name, test := range map[string]struct {
		code, providerError string
		want                apperr.Code
	}{
		"the user refuses":       {providerError: "access_denied", want: apperr.ConnectionConsentRefused},
		"the provider fails":     {providerError: "server_error", want: apperr.ConnectionExchangeFailed},
		"no code":                {want: apperr.ConnectionExchangeFailed},
		"the code is not wanted": {code: "stolen-code", want: apperr.ConnectionExchangeFailed},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			state := f.start(t, "fake").Get("state")
			_, err := f.connections.Complete(context.Background(), f.user, state, test.code, test.providerError)
			wantCode(t, err, test.want)
			if connections := f.list(t); len(connections) != 0 {
				t.Errorf("connections: %+v", connections)
			}
			_, err = f.connections.Complete(context.Background(), f.user, state, "good-code", "")
			wantCode(t, err, apperr.ConnectionInvalidState)
		})
	}
}

func TestStartRefusals(t *testing.T) {
	f := newFixture(t)
	_, err := f.connections.Start(context.Background(), f.user, "unknown", app.Return{})
	var invalid *apperr.Error
	if !errors.As(err, &invalid) || len(invalid.Fields) != 1 || invalid.Fields[0].Code != apperr.ConnectionUnknownService ||
		invalid.Fields[0].Pointer != "/serviceId" {
		t.Errorf("unknown service: %v", err)
	}
	_, err = f.connections.Start(context.Background(), f.user, "unregistered", app.Return{})
	wantCode(t, err, apperr.ProviderUnavailable)
}

func TestAnExpiringTokenIsRefreshed(t *testing.T) {
	f := newFixture(t)
	f.connect(t, "fake")
	// One hour minus the margin: still valid, but about to expire.
	f.clock.Advance(59*time.Minute + 30*time.Second)
	if token := f.token(t); token != "access-2" {
		t.Fatalf("token %q", token)
	}
	if token := f.token(t); token != "access-2" {
		t.Fatalf("token after the refresh %q", token)
	}

	// A provider that sends no new refresh token keeps the current one valid.
	f.provider.set(func() { f.provider.omitRefresh = true })
	f.clock.Advance(2 * time.Hour)
	f.token(t)
	f.clock.Advance(2 * time.Hour)
	f.token(t)
	if used := f.provider.usedRefreshTokens(); !slices.Equal(used, []string{"refresh-1", "refresh-2", "refresh-2"}) {
		t.Errorf("refresh tokens used: %v", used)
	}
}

func TestATokenWithoutExpiryIsNeverRefreshed(t *testing.T) {
	f := newFixture(t)
	f.provider.set(func() { f.provider.lifetime = 0 })
	f.connect(t, "fake")
	f.clock.Advance(1000 * time.Hour)
	if token := f.token(t); token != "access-1" || len(f.provider.usedRefreshTokens()) != 0 {
		t.Errorf("token %q, refreshes %v", token, f.provider.usedRefreshTokens())
	}
}

func TestARefusedRefreshAsksForANewAuthorization(t *testing.T) {
	f := newFixture(t)
	f.connect(t, "fake")
	before := f.list(t)[0]
	f.clock.Advance(2 * time.Hour)
	f.provider.set(func() { f.provider.status, f.provider.errorCode = http.StatusBadRequest, "invalid_grant" })

	_, err := f.connections.AccessToken(context.Background(), f.user, "fake")
	wantCode(t, err, apperr.ConnectionNeedsReauth)
	lost := f.list(t)[0]
	if lost.Status != app.StatusNeedsReauth || lost.StatusReason != app.ReasonRevoked || !sameTime(lost.StatusChangedAt, f.clock.Now()) {
		t.Errorf("lost at %v: %+v", f.clock.Now(), lost)
	}
	// The provider is not asked again.
	f.provider.set(func() { f.provider.status = 0 })
	_, err = f.connections.AccessToken(context.Background(), f.user, "fake")
	wantCode(t, err, apperr.ConnectionNeedsReauth)
	if used := f.provider.usedRefreshTokens(); len(used) != 0 {
		t.Errorf("refreshes: %v", used)
	}

	// Authorizing again restores the same connection, which workflows name.
	f.connect(t, "fake")
	restored := f.list(t)[0]
	if restored.ID != before.ID || restored.Status != app.StatusConnected || restored.StatusReason != "" {
		t.Errorf("after authorizing again: %+v, before %+v", restored, before)
	}
	f.token(t)

	// Authorizing once more changes nothing to since when it is connected.
	f.clock.Advance(time.Minute)
	f.connect(t, "fake")
	if again := f.list(t)[0]; !again.StatusChangedAt.Equal(restored.StatusChangedAt) {
		t.Errorf("connected since %v, then since %v", restored.StatusChangedAt, again.StatusChangedAt)
	}
}

// sameTime forgives the precision of PostgreSQL.
func sameTime(a, b time.Time) bool { return a.Sub(b).Abs() < time.Millisecond }

func TestAnAccessThatCannotBeRenewedHasExpired(t *testing.T) {
	f := newFixture(t)
	f.provider.set(func() { f.provider.withoutRefresh = true })
	f.connect(t, "fake")
	f.clock.Advance(2 * time.Hour)
	_, err := f.connections.AccessToken(context.Background(), f.user, "fake")
	wantCode(t, err, apperr.ConnectionNeedsReauth)
	if c := f.list(t)[0]; c.Status != app.StatusNeedsReauth || c.StatusReason != app.ReasonExpired {
		t.Errorf("connection: %+v", c)
	}
}

func TestGetOneConnection(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	f.connect(t, "fake")
	f.connect(t, "other")
	want := f.list(t)[1]
	got, err := f.connections.Get(ctx, f.user, want.ID.String())
	if err != nil || got.ID != want.ID || got.ProviderID != "other" || !slices.Equal(got.Scopes, []string{"read", "write"}) {
		t.Errorf("Get() = %+v, %v", got, err)
	}
	// The connection of someone else is as absent as one that never was.
	_, err = f.connections.Get(ctx, uuid.NewV7(), want.ID.String())
	wantCode(t, err, apperr.ConnectionNotFound)
	for _, unknown := range []string{uuid.NewV7().String(), "", "not an id"} {
		_, err = f.connections.Get(ctx, f.user, unknown)
		wantCode(t, err, apperr.ConnectionNotFound)
	}
}

func TestAnOutageKeepsTheConnection(t *testing.T) {
	for name, test := range map[string]struct {
		status    int
		errorCode string
		want      apperr.Code
	}{
		"server error":  {status: http.StatusInternalServerError, want: apperr.ProviderUnavailable},
		"rate limit":    {status: http.StatusTooManyRequests, want: apperr.ProviderRateLimited},
		"our own error": {status: http.StatusUnauthorized, errorCode: "invalid_client", want: apperr.ProviderUnavailable},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			f.connect(t, "fake")
			f.clock.Advance(2 * time.Hour)
			f.provider.set(func() { f.provider.status, f.provider.errorCode = test.status, test.errorCode })
			_, err := f.connections.AccessToken(context.Background(), f.user, "fake")
			wantCode(t, err, test.want)
			if c := f.list(t)[0]; c.Status != app.StatusConnected {
				t.Errorf("status %q", c.Status)
			}
			f.provider.set(func() { f.provider.status = 0 })
			f.token(t)
		})
	}
}

// A provider that rotates refresh tokens refuses the second use of one.
func TestConcurrentCallsRefreshOnce(t *testing.T) {
	f := newFixture(t)
	f.connect(t, "fake")
	f.clock.Advance(2 * time.Hour)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if token, err := f.connections.AccessToken(context.Background(), f.user, "fake"); err != nil || token != "access-2" {
				t.Errorf("AccessToken() = %q, %v", token, err)
			}
		})
	}
	wg.Wait()
	if used := f.provider.usedRefreshTokens(); len(used) != 1 {
		t.Errorf("refreshes: %v", used)
	}
}

// The provider may have replaced the refresh token: the answer is stored even if
// nobody waits for it anymore.
func TestACallerThatGivesUpDoesNotLoseTheRefresh(t *testing.T) {
	f := newFixture(t)
	f.connect(t, "fake")
	f.clock.Advance(2 * time.Hour)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	f.provider.set(func() { f.provider.onRefresh = func(*http.Request) { cancel() } })

	_, err := f.connections.AccessToken(ctx, f.user, "fake")
	wantCode(t, err, apperr.ProviderUnavailable)
	f.connections.Wait()
	if token := f.token(t); token != "access-2" || len(f.provider.usedRefreshTokens()) != 1 {
		t.Errorf("token %q, refreshes %v", token, f.provider.usedRefreshTokens())
	}
}

// The API always says how long to wait.
func TestTheWaitOfALimitedRefresh(t *testing.T) {
	f := newFixture(t)
	f.connect(t, "fake")
	f.clock.Advance(2 * time.Hour)
	for named, want := range map[string]time.Duration{
		"": time.Minute, "soon": time.Minute, "0": time.Minute, "-5": time.Minute, "7": 7 * time.Second, "900000": 24 * time.Hour,
		f.clock.Now().Add(-time.Hour).UTC().Format(http.TimeFormat): time.Minute,
		f.clock.Now().Add(time.Hour).UTC().Format(http.TimeFormat):  time.Hour,
	} {
		f.provider.set(func() { f.provider.status, f.provider.retryAfter = http.StatusTooManyRequests, named })
		_, err := f.connections.AccessToken(context.Background(), f.user, "fake")
		wantCode(t, err, apperr.ProviderRateLimited)
		// A date has the precision of a second.
		if limited, ok := errors.AsType[catalog.RateLimitedError](err); !ok || (limited.RetryAfter-want).Abs() > time.Second {
			t.Errorf("%q: wait %v, want %v", named, limited.RetryAfter, want)
		}
	}
}

func TestARefusedRequestIsNotSentAgain(t *testing.T) {
	f := newFixture(t)
	f.connect(t, "fake")
	f.clock.Advance(2 * time.Hour)
	before := 0
	f.provider.set(func() {
		before = f.provider.requests
		f.provider.status = http.StatusInternalServerError
	})
	_, err := f.connections.AccessToken(context.Background(), f.user, "fake")
	wantCode(t, err, apperr.ProviderUnavailable)
	f.provider.set(func() {
		if sent := f.provider.requests - before; sent != 1 {
			t.Errorf("%d requests for one refresh", sent)
		}
	})
}

func TestClientCredentialsTravelAsDeclared(t *testing.T) {
	f := newFixture(t)
	f.connect(t, "fake")
	f.provider.set(func() {
		if f.provider.inBody != 0 {
			t.Errorf("by default they are sent in the header: %d requests had them in the body", f.provider.inBody)
		}
	})
	f.connect(t, "other")
	f.provider.set(func() {
		if f.provider.inBody != 1 {
			t.Errorf("client_auth: body: %d requests had them in the body", f.provider.inBody)
		}
	})
}

func TestTheDatabaseHoldsNoTokenInClear(t *testing.T) {
	f := newFixture(t)
	f.connect(t, "fake")
	f.clock.Advance(2 * time.Hour)
	f.token(t)
	var row string
	if err := f.pool.QueryRow(context.Background(), `SELECT encode(access_token, 'escape') || encode(refresh_token, 'escape') FROM connection_tokens`).Scan(&row); err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"access-2", "refresh-2"} {
		if strings.Contains(row, secret) {
			t.Errorf("the database holds %q in clear", secret)
		}
	}
}

func TestTheSecretIsStoredSealed(t *testing.T) {
	f := newFixture(t)
	f.connect(t, "fake")
	var sealed []byte
	if err := f.pool.QueryRow(context.Background(), `SELECT secret FROM connection_tokens`).Scan(&sealed); err != nil {
		t.Fatal(err)
	}
	if len(sealed) == 0 || strings.Contains(string(sealed), "webhook-secret-value") {
		t.Errorf("stored secret: %q", sealed)
	}
	// It is bound to its connection and to its column.
	connectionID := f.list(t)[0].ID
	if opened, err := f.envelope.Open(sealed, aad.Secret(connectionID)); err != nil || string(opened) != webhookURL {
		t.Errorf("Open() = %q, %v", opened, err)
	}
	if _, err := f.envelope.Open(sealed, aad.AccessToken(connectionID)); err == nil {
		t.Error("the secret opens as an access token")
	}
	// A provider without Module.Secret keeps nothing.
	f.connect(t, "other")
	var kept int
	if err := f.pool.QueryRow(context.Background(), `SELECT count(secret) FROM connection_tokens`).Scan(&kept); err != nil || kept != 1 {
		t.Errorf("secrets = %d, %v", kept, err)
	}

	// An answer without the secret fails, without quoting it in the logs.
	f.provider.set(func() { f.provider.webhook = map[string]string{"token": "leaked-value"} })
	state := f.start(t, "fake").Get("state")
	_, err := f.connections.Complete(context.Background(), f.user, state, "good-code", "")
	wantCode(t, err, apperr.ConnectionExchangeFailed)
	if logs := f.logs.String(); strings.Contains(logs, "leaked-value") || strings.Contains(logs, "webhook-secret-value") {
		t.Errorf("logs: %s", logs)
	}
}

func TestAccessTokenOfNoConnection(t *testing.T) {
	f := newFixture(t)
	f.connect(t, "fake")
	_, err := f.connections.AccessToken(context.Background(), uuid.NewV7(), "fake")
	wantCode(t, err, apperr.ConnectionNotFound)
	_, err = f.connections.AccessToken(context.Background(), f.user, "other")
	wantCode(t, err, apperr.ConnectionNotFound)
}

func TestListPagesTheConnectionsOfOneUser(t *testing.T) {
	f := newFixture(t)
	f.connect(t, "fake")
	f.connect(t, "other")
	ctx := context.Background()

	first, cursor, err := f.connections.List(ctx, f.user, "", 1, "")
	if err != nil || len(first) != 1 || first[0].ProviderID != "fake" || cursor == "" {
		t.Fatalf("first page: %+v %q %v", first, cursor, err)
	}
	second, last, err := f.connections.List(ctx, f.user, "", 1, cursor)
	if err != nil || len(second) != 1 || second[0].ProviderID != "other" || last != "" {
		t.Fatalf("second page: %+v %q %v", second, last, err)
	}
	if others, _, err := f.connections.List(ctx, uuid.NewV7(), "", 0, cursor); err != nil || len(others) != 0 {
		t.Errorf("another user: %+v %v", others, err)
	}
	if one, next, err := f.connections.List(ctx, f.user, "other", 0, ""); err != nil || len(one) != 1 || one[0].ProviderID != "other" || next != "" {
		t.Errorf("one service: %+v %q %v", one, next, err)
	}
	if none, _, err := f.connections.List(ctx, f.user, "unregistered", 0, ""); err != nil || len(none) != 0 {
		t.Errorf("a service without connection: %+v %v", none, err)
	}
	for _, bad := range []struct {
		limit  int
		cursor string
	}{{limit: -1}, {limit: 101}, {cursor: "not a cursor"}} {
		_, _, err := f.connections.List(ctx, f.user, "", bad.limit, bad.cursor)
		wantCode(t, err, apperr.RequestInvalid)
	}
}

func TestNoSecretReachesTheLogs(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	state := f.start(t, "fake").Get("state")
	_, _ = f.connections.Complete(ctx, f.user, state, "stolen-code", "")
	f.connect(t, "fake")
	f.clock.Advance(2 * time.Hour)
	f.provider.set(func() { f.provider.status, f.provider.errorCode = http.StatusBadRequest, "invalid_grant" })
	_, _ = f.connections.AccessToken(ctx, f.user, "fake")

	logs := f.logs.String()
	if !strings.Contains(logs, "code exchange failed") || !strings.Contains(logs, "token refresh failed") {
		t.Fatalf("the failures were not logged: %s", logs)
	}
	for _, secret := range []string{clientSecret, "stolen-code", "good-code", state, "access-1", "refresh-1", "code_verifier"} {
		if strings.Contains(logs, secret) {
			t.Errorf("the logs hold %q: %s", secret, logs)
		}
	}
}
