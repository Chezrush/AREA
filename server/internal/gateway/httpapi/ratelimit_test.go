package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/Chezrush/AREA/server/internal/gateway/httpapi"
	"github.com/Chezrush/AREA/server/internal/gateway/ratelimit"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
	"github.com/Chezrush/AREA/server/internal/platform/logging"
)

// fakeLimiter counts in memory, with the semantics of ratelimit.Redis on a
// clock that the test moves. Its err makes every call fail.
type fakeLimiter struct {
	clock *clock.Fake
	count map[string]int
	ends  map[string]time.Time
	err   error
}

func newFakeLimiter() *fakeLimiter {
	return &fakeLimiter{clock: clock.NewFake(time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)), count: map[string]int{}, ends: map[string]time.Time{}}
}

func (f *fakeLimiter) Take(_ context.Context, rules ...ratelimit.Rule) (time.Duration, error) {
	if f.err != nil {
		return 0, f.err
	}
	var wait time.Duration
	for _, rule := range rules {
		if !f.clock.Now().Before(f.ends[rule.Key]) {
			delete(f.count, rule.Key)
		}
		if f.count[rule.Key] >= rule.Limit {
			wait = max(wait, f.ends[rule.Key].Sub(f.clock.Now()))
		}
	}
	if wait > 0 {
		return wait, nil
	}
	for _, rule := range rules {
		if f.count[rule.Key] == 0 {
			f.ends[rule.Key] = f.clock.Now().Add(rule.Window)
		}
		f.count[rule.Key]++
	}
	return 0, nil
}

func (f *fakeLimiter) Refund(_ context.Context, rules ...ratelimit.Rule) error {
	for _, rule := range rules {
		if f.count[rule.Key] > 0 {
			f.count[rule.Key]--
		}
	}
	return f.err
}

func (f *fakeLimiter) Clear(_ context.Context, keys ...string) error {
	for _, key := range keys {
		delete(f.count, key)
	}
	return f.err
}

// noLimits lets every attempt through, for the tests of other things.
func noLimits() httpapi.AuthLimits {
	generous := httpapi.AttemptLimit{PerAccount: 1000, PerIP: 1000, Window: time.Minute}
	return httpapi.AuthLimits{
		Limiter: newFakeLimiter(), Login: generous, Register: generous, Confirm: generous,
		SecondStep: generous, TOTPConfirm: generous, PasswordReset: generous, PasswordResetConfirm: generous,
		SecondStep: generous, TOTPConfirm: generous,
		Runs:             httpapi.UserLimit{PerUser: 1000, Window: time.Minute},
		TrustedProxyHops: 1, Logger: slog.New(slog.DiscardHandler),
	}
}

// limited is a gateway with small limits, whose logs are kept.
type limited struct {
	t        *testing.T
	server   *httpapi.Server
	handler  http.Handler
	identity *fakeIdentity
	limiter  *fakeLimiter
	logs     *bytes.Buffer
}

func newLimited(t *testing.T, hops int) *limited {
	t.Helper()
	l := &limited{t: t, identity: &fakeIdentity{}, limiter: newFakeLimiter(), logs: &bytes.Buffer{}}
	logger := logging.New(l.logs, "gateway", slog.LevelInfo, false)
	server := httpapi.NewServer(fakeChecker{}, l.identity, time.Second, fakeConnector{}, time.Second, &fakeWorkflows{}, time.Second, &fakeRuns{}, time.Second, oauthSettings,
		httpapi.AuthLimits{
			Limiter:     l.limiter,
			Login:       httpapi.AttemptLimit{PerAccount: 3, PerIP: 5, Window: 15 * time.Minute, PerEmail: 8, EmailWindow: time.Hour},
			Register:    httpapi.AttemptLimit{PerAccount: 2, PerIP: 3, Window: time.Hour},
			Confirm:     httpapi.AttemptLimit{PerAccount: 2, PerIP: 3, Window: time.Hour},
			SecondStep:  httpapi.AttemptLimit{PerAccount: 2, PerIP: 3, Window: 15 * time.Minute, PerEmail: 4, EmailWindow: time.Hour},
			TOTPConfirm: httpapi.AttemptLimit{PerAccount: 2, PerIP: 3, Window: 15 * time.Minute},
			// The limits that the server ships with.
			PasswordReset:        httpapi.AttemptLimit{PerAccount: 5, PerIP: 10, Window: time.Hour},
			PasswordResetConfirm: httpapi.AttemptLimit{PerIP: 10, Window: 15 * time.Minute},
			TrustedProxyHops:     hops,
			Logger:               logger,
		})
	handler, err := httpapi.NewHandler(server, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	l.server, l.handler = server, handler
	return l
}

// send posts body with X-Forwarded-For, when forwarded is not empty.
func (l *limited) send(path, body, forwarded string) *httptest.ResponseRecorder {
	l.t.Helper()
	req := httptest.NewRequestWithContext(l.t.Context(), http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if forwarded != "" {
		req.Header.Set("X-Forwarded-For", forwarded)
	}
	rec := httptest.NewRecorder()
	l.handler.ServeHTTP(rec, req)
	return rec
}

// typed is the password of the requests, looked for in the logs.
const typed = "hunter2 is what was typed"

func (l *limited) login(email, forwarded string) *httptest.ResponseRecorder {
	l.t.Helper()
	return l.send("/v1/auth/login", `{"email":"`+email+`","password":"`+typed+`","session":"bearer"}`, forwarded)
}

func (l *limited) register(email, forwarded string) *httptest.ResponseRecorder {
	l.t.Helper()
	return l.send("/v1/auth/register", `{"email":"`+email+`","password":"`+typed+`"}`, forwarded)
}

func (l *limited) confirm(token, forwarded string) *httptest.ResponseRecorder {
	l.t.Helper()
	return l.send("/v1/auth/confirm", `{"token":"`+token+`","password":"`+typed+`"}`, forwarded)
}

func TestConfirmationIsLimitedPerTokenAndPerAddress(t *testing.T) {
	l := newLimited(t, 1)
	for range 2 {
		expect(t, l.confirm("first", "203.0.113.7"), http.StatusNoContent)
	}
	expect(t, l.confirm("first", "203.0.113.8"), http.StatusTooManyRequests)
	expect(t, l.confirm("second", "203.0.113.7"), http.StatusNoContent)
	expect(t, l.confirm("third", "203.0.113.7"), http.StatusTooManyRequests)
}

var errWrongCredentials = apperr.ToGRPC("area.identity", apperr.New(apperr.AuthInvalidCredentials, "wrong"))

func expect(t *testing.T, rec *httptest.ResponseRecorder, status int) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status %d, want %d: %s", rec.Code, status, rec.Body)
	}
}

func TestLoginIsLimitedAfterFailuresAndOpensAgainAfterTheDelay(t *testing.T) {
	l := newLimited(t, 1)
	l.identity.err = errWrongCredentials
	for range 3 {
		expect(t, l.login("ada@example.org", "203.0.113.7"), http.StatusUnauthorized)
	}
	l.limiter.clock.Advance(5*time.Minute - 500*time.Millisecond)
	// The case of the address does not give more attempts, nor does a right
	// password pass while the limit holds.
	l.identity.err, l.identity.login = nil, nil
	refused := l.login("ADA@example.org", "203.0.113.7")
	expect(t, refused, http.StatusTooManyRequests)
	if got := refused.Header().Get("Retry-After"); got != "601" {
		t.Fatalf("Retry-After = %q, want the seconds left, rounded up", got)
	}
	var problem httpapi.Problem
	if err := json.Unmarshal(refused.Body.Bytes(), &problem); err != nil || problem.Code != "auth.rate_limited" {
		t.Fatalf("problem = %s (%v)", refused.Body, err)
	}
	if l.identity.login != nil {
		t.Fatal("a refused attempt reached identity")
	}
	// Somebody else, and the same account from elsewhere, are not concerned.
	expect(t, l.login("ada@example.org", "198.51.100.1"), http.StatusOK)

	l.limiter.clock.Advance(11 * time.Minute)
	expect(t, l.login("ada@example.org", "203.0.113.7"), http.StatusOK)
}

func TestOnlyFailedLoginsCount(t *testing.T) {
	l := newLimited(t, 1)
	for name, err := range map[string]error{
		"success":             nil,
		"email not confirmed": apperr.ToGRPC("area.identity", apperr.New(apperr.AuthEmailNotConfirmed, "not yet")),
		"identity down":       status.Error(codes.Unavailable, "down"),
	} {
		l.identity.err = err
		for range 10 {
			if rec := l.login("ada@example.org", "203.0.113.7"); rec.Code == http.StatusTooManyRequests {
				t.Fatalf("%s counts as a failure", name)
			}
		}
	}
}

func (l *limited) reauthenticate(forwarded string) *httptest.ResponseRecorder {
	l.t.Helper()
	req := httptest.NewRequestWithContext(l.t.Context(), http.MethodPost, "/v1/auth/reauthenticate", strings.NewReader(`{"password":"`+typed+`"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer live")
	req.Header.Set("X-Forwarded-For", forwarded)
	rec := httptest.NewRecorder()
	l.handler.ServeHTTP(rec, req)
	return rec
}

func TestAWrongReauthenticationCountsAsAFailedLogin(t *testing.T) {
	l := newLimited(t, 1)
	l.identity.live = map[string]bool{"live": true}
	// Successes are given back.
	for range 10 {
		expect(t, l.reauthenticate("203.0.113.7"), http.StatusOK)
	}
	l.identity.reauthErr = errWrongCredentials
	for range 3 {
		expect(t, l.reauthenticate("203.0.113.7"), http.StatusUnauthorized)
	}
	l.identity.reauthErr, l.identity.reauthenticate = nil, nil
	expect(t, l.reauthenticate("203.0.113.7"), http.StatusTooManyRequests)
	if l.identity.reauthenticate != nil {
		t.Fatal("a refused attempt reached identity")
	}
	// The same budget as the login of this account from this address.
	expect(t, l.login(account().GetEmail(), "203.0.113.7"), http.StatusTooManyRequests)
	if strings.Contains(l.logs.String(), typed) || strings.Contains(l.logs.String(), account().GetEmail()) {
		t.Fatal("the password or the address is in the logs")
	}
}

func TestACallerWhoLeavesKeepsTheAttempt(t *testing.T) {
	l := newLimited(t, 0)
	ctx, leave := context.WithCancel(t.Context())
	leave()
	for range 3 {
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/v1/auth/login",
			strings.NewReader(`{"email":"ada@example.org","password":"p","session":"bearer"}`))
		req.Header.Set("Content-Type", "application/json")
		l.handler.ServeHTTP(httptest.NewRecorder(), req)
	}
	expect(t, l.login("ada@example.org", ""), http.StatusTooManyRequests)
}

func TestLoginIsLimitedPerIPAcrossAccounts(t *testing.T) {
	l := newLimited(t, 1)
	l.identity.err = errWrongCredentials
	for _, name := range []string{"a", "b", "c", "d", "e"} {
		expect(t, l.login(name+"@example.org", "203.0.113.7"), http.StatusUnauthorized)
	}
	expect(t, l.login("f@example.org", "203.0.113.7"), http.StatusTooManyRequests)
}

func TestLoginIsLimitedPerAccountAcrossAddresses(t *testing.T) {
	l := newLimited(t, 1)
	// Successful logins are given back: they never fill the limit of an account.
	for i := range 20 {
		expect(t, l.login("ada@example.org", fmt.Sprintf("198.51.100.%d", i)), http.StatusOK)
	}
	// An unknown address gets the very same answers as a known one.
	// Each uses its own addresses, so that the limit of an address does not interfere.
	for n, email := range []string{"ada@example.org", "nobody@example.org"} {
		l.identity.err = errWrongCredentials
		for i := range 8 {
			expect(t, l.login(email, fmt.Sprintf("203.0.%d.%d", 113+n, i/3)), http.StatusUnauthorized)
		}
		// Neither a new address nor the right password passes.
		l.identity.err = nil
		refused := l.login(email, "192.0.2.200")
		expect(t, refused, http.StatusTooManyRequests)
		if got := refused.Header().Get("Retry-After"); got != "3600" {
			t.Fatalf("%s: Retry-After = %q", email, got)
		}
	}
	l.limiter.clock.Advance(time.Hour)
	expect(t, l.login("ada@example.org", "192.0.2.200"), http.StatusOK)
}

func TestRegistrationIsLimited(t *testing.T) {
	t.Run("per IP, successes included", func(t *testing.T) {
		l := newLimited(t, 1)
		for _, name := range []string{"a", "b", "c"} {
			expect(t, l.register(name+"@example.org", "203.0.113.7"), http.StatusCreated)
		}
		refused := l.register("d@example.org", "203.0.113.7")
		expect(t, refused, http.StatusTooManyRequests)
		if got := refused.Header().Get("Retry-After"); got != "3600" {
			t.Fatalf("Retry-After = %q", got)
		}
		l.limiter.clock.Advance(time.Hour)
		expect(t, l.register("d@example.org", "203.0.113.7"), http.StatusCreated)
	})
	t.Run("per address, across IP addresses, whether or not it is taken", func(t *testing.T) {
		l := newLimited(t, 1)
		l.identity.err = apperr.ToGRPC("area.identity", apperr.Invalid(
			apperr.Field{Pointer: "/email", Code: apperr.AuthEmailTaken, Message: "taken"}))
		expect(t, l.register("ada@example.org", "203.0.113.1"), http.StatusUnprocessableEntity)
		expect(t, l.register("Ada@example.org", "203.0.113.2"), http.StatusUnprocessableEntity)
		expect(t, l.register("ada@example.org", "203.0.113.3"), http.StatusTooManyRequests)
	})
}

func TestRefusalsMatchTheContract(t *testing.T) {
	router := loadContract(t)
	l := newLimited(t, 0)
	l.identity.err = errWrongCredentials
	for path, body := range map[string]string{
		"/v1/auth/login":    `{"email":"ada@example.org","password":"p","session":"bearer"}`,
		"/v1/auth/register": registerBody,
	} {
		for range 3 {
			l.send(path, body, "")
		}
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		res := serveRequest(t, router, l.server, req)
		if res.status != http.StatusTooManyRequests || res.header.Get("Retry-After") == "" {
			t.Fatalf("%s: status %d, headers %v", path, res.status, res.header)
		}
	}
}

// The limits count the address that our proxies saw, not what the caller wrote.
func TestClientAddressBehindProxies(t *testing.T) {
	// httptest requests come from 192.0.2.1.
	for name, c := range map[string]struct {
		hops      int
		forwarded string
		want      string
	}{
		"one proxy":                     {1, "203.0.113.7", "203.0.113.7"},
		"forged entry before the proxy": {1, "10.9.9.9, 203.0.113.7", "203.0.113.7"},
		"two proxies":                   {2, "10.9.9.9, 203.0.113.7, 172.18.0.2", "203.0.113.7"},
		"fewer entries than proxies":    {2, "10.9.9.9", "192.0.2.1"},
		"not an address":                {1, "unknown", "192.0.2.1"},
		"no header":                     {1, "", "192.0.2.1"},
		"header not trusted":            {0, "203.0.113.7", "192.0.2.1"},
		"IPv4 written as IPv6":          {1, "::ffff:203.0.113.7", "203.0.113.7"},
		"IPv6":                          {1, "2001:db8::1", "2001:db8::1"},
	} {
		l := newLimited(t, c.hops)
		expect(t, l.login("ada@example.org", c.forwarded), http.StatusOK)
		if want := `"client_ip":"` + c.want + `"`; !strings.Contains(l.logs.String(), want) {
			t.Errorf("%s: logs lack %s: %s", name, want, l.logs)
		}
	}
}

func TestAForgedHeaderDoesNotResetTheLimit(t *testing.T) {
	l := newLimited(t, 1)
	l.identity.err = errWrongCredentials
	for _, forged := range []string{"1.1.1.1", "2.2.2.2", "3.3.3.3"} {
		expect(t, l.login("ada@example.org", forged+", 203.0.113.7"), http.StatusUnauthorized)
	}
	expect(t, l.login("ada@example.org", "4.4.4.4, 203.0.113.7"), http.StatusTooManyRequests)
}

func TestOneIPv6NetworkIsOneCaller(t *testing.T) {
	l := newLimited(t, 1)
	l.identity.err = errWrongCredentials
	for _, addr := range []string{"2001:db8:0:1::1", "2001:db8:0:1::2", "2001:db8:0:1:ffff::3"} {
		expect(t, l.login("ada@example.org", addr), http.StatusUnauthorized)
	}
	expect(t, l.login("ada@example.org", "2001:db8:0:1::4"), http.StatusTooManyRequests)
	expect(t, l.login("ada@example.org", "2001:db8:0:2::1"), http.StatusUnauthorized)
}

func TestEveryAttemptIsLoggedWithoutSecrets(t *testing.T) {
	l := newLimited(t, 1)
	l.register("ada@example.org", "203.0.113.7")
	l.identity.err = errWrongCredentials
	for range 4 {
		l.login("ada@example.org", "203.0.113.7")
	}

	var outcomes []string
	for line := range strings.Lines(l.logs.String()) {
		var entry struct {
			Time      time.Time `json:"time"`
			Msg       string    `json:"msg"`
			Operation string    `json:"operation"`
			ClientIP  string    `json:"client_ip"`
			Outcome   string    `json:"outcome"`
		}
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatal(err)
		}
		if entry.Msg != "authentication attempt" || entry.Time.IsZero() || entry.ClientIP != "203.0.113.7" {
			t.Fatalf("line = %s", line)
		}
		outcomes = append(outcomes, entry.Operation+" "+entry.Outcome)
	}
	want := "register success, login auth.invalid_credentials, login auth.invalid_credentials, login auth.invalid_credentials, login auth.rate_limited"
	if got := strings.Join(outcomes, ", "); got != want {
		t.Fatalf("outcomes = %s", got)
	}
	for _, forbidden := range []string{typed, "ada@example.org"} {
		if strings.Contains(l.logs.String(), forbidden) {
			t.Fatalf("the logs hold %q", forbidden)
		}
	}
}

// Redis down must not stop everybody from logging in, and must be visible.
func TestAttemptsPassWhenTheCountersCannotBeReached(t *testing.T) {
	l := newLimited(t, 1)
	l.limiter.err = errors.New("connection refused")
	for range 10 {
		expect(t, l.login("ada@example.org", "203.0.113.7"), http.StatusOK)
	}
	if !strings.Contains(l.logs.String(), `"level":"ERROR","msg":"rate limit not enforced"`) {
		t.Fatalf("logs = %s", l.logs)
	}
}

func TestASuccessWhileTheCountersAreDownGivesNothingBack(t *testing.T) {
	l := newLimited(t, 1)
	l.identity.err = errWrongCredentials
	for range 3 {
		expect(t, l.login("ada@example.org", "203.0.113.7"), http.StatusUnauthorized)
	}
	l.identity.err, l.limiter.err = nil, errors.New("connection refused")
	expect(t, l.login("ada@example.org", "203.0.113.7"), http.StatusOK)
	l.limiter.err = nil
	expect(t, l.login("ada@example.org", "203.0.113.7"), http.StatusTooManyRequests)
}

func TestACallerWhoLeavesIsNotAnError(t *testing.T) {
	l := newLimited(t, 0)
	var logs bytes.Buffer
	handler, err := httpapi.NewHandler(l.server, logging.New(&logs, "gateway", slog.LevelInfo, false))
	if err != nil {
		t.Fatal(err)
	}
	ctx, leave := context.WithCancel(t.Context())
	leave()
	send := func() {
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/v1/auth/login", strings.NewReader(loginBody("bearer")))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		expect(t, rec, 499)
	}
	l.identity.err = status.Error(codes.Canceled, "context canceled")
	send()
	l.limiter.err = context.Canceled
	l.identity.login = nil
	send()
	if l.identity.login != nil {
		t.Error("identity was called for a caller who left")
	}
	if all := logs.String() + l.logs.String(); strings.Contains(all, `"level":"ERROR"`) || !strings.Contains(all, "client left") {
		t.Errorf("logs = %s", all)
	}
}

// Only a caller who left is excused: the same error of a service is a failure for one who waits.
func TestACancellationInsideTheServerIsAnError(t *testing.T) {
	l := newLimited(t, 0)
	l.identity.err = status.Error(codes.Canceled, "context canceled")
	expect(t, l.login("ada@example.org", ""), http.StatusInternalServerError)
}
