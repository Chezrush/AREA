package httpapi_test

import (
	"cmp"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	identityv1 "github.com/Chezrush/AREA/server/gen/area/identity/v1"
	"github.com/Chezrush/AREA/server/internal/gateway/httpapi"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/authtoken"
)

// fakeIdentity records the last request and answers err, or a created user.
type fakeIdentity struct {
	register *identityv1.RegisterRequest
	confirm  *identityv1.ConfirmEmailRequest
	login    *identityv1.LoginRequest
	err      error
	// live holds the sessions that ValidateSession accepts.
	live map[string]bool
	// logoutUser is the user that the context of Logout carried.
	logoutUser string
	// reauthenticate is the last request, reauthUser the user that its context
	// carried, and reauthErr its answer.
	reauthenticate *identityv1.ReauthenticateRequest
	reauthUser     string
	reauthErr      error
	// factorToken is the session token of the last call about the second factor, factorUser the
	// user that its context carried, confirmCode the code given, and factorErr their answer.
	factorToken, factorUser, confirmCode string
	passkeyRequest                       any // the last request about a passkey that names one
	factorErr                            error
	resetRequest                         *identityv1.RequestPasswordResetRequest
	reset                                *identityv1.ResetPasswordRequest
	resetErr                             error
	// secondStep makes Login answer a challenge instead of a session.
	secondStep bool
	// enrolment makes that challenge one of a first enrollment.
	enrolment bool
	complete  *identityv1.CompleteSecondStepRequest
	stepErr   error
	passedAt  *timestamppb.Timestamp
}

func (f *fakeIdentity) Register(_ context.Context, in *identityv1.RegisterRequest, _ ...grpc.CallOption) (*identityv1.RegisterResponse, error) {
	f.register = in
	if f.err != nil {
		return nil, f.err
	}
	return &identityv1.RegisterResponse{User: &identityv1.User{
		Id: "0198c0de-0000-7000-8000-000000000000", Email: in.GetEmail(),
		CreatedAt: timestamppb.New(time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)),
	}}, nil
}

func (f *fakeIdentity) ConfirmEmail(_ context.Context, in *identityv1.ConfirmEmailRequest, _ ...grpc.CallOption) (*identityv1.ConfirmEmailResponse, error) {
	f.confirm = in
	return &identityv1.ConfirmEmailResponse{}, f.err
}

func (f *fakeIdentity) RequestPasswordReset(_ context.Context, in *identityv1.RequestPasswordResetRequest, _ ...grpc.CallOption) (*identityv1.RequestPasswordResetResponse, error) {
	f.resetRequest = in
	return &identityv1.RequestPasswordResetResponse{}, f.err
}

func (f *fakeIdentity) ResetPassword(_ context.Context, in *identityv1.ResetPasswordRequest, _ ...grpc.CallOption) (*identityv1.ResetPasswordResponse, error) {
	f.reset = in
	if err := cmp.Or(f.resetErr, f.err); err != nil {
		return nil, err
	}
	return &identityv1.ResetPasswordResponse{User: account()}, nil
}

const registerBody = `{"email":"ada@example.org","password":"correct horse battery"}`

func post(t *testing.T, identity *fakeIdentity, path, body string, header map[string]string) response {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for name, value := range header {
		req.Header.Set(name, value)
	}
	return serveRequest(t, loadContract(t), newServer(fakeChecker{}, identity), req)
}

func TestRegisterMatchesContract(t *testing.T) {
	identity := &fakeIdentity{}
	res := post(t, identity, "/v1/auth/register", registerBody, map[string]string{"Idempotency-Key": "key-1"})
	if res.status != http.StatusCreated {
		t.Fatalf("status %d: %s", res.status, res.body)
	}
	var user httpapi.User
	if err := json.Unmarshal(res.body, &user); err != nil {
		t.Fatal(err)
	}
	if user.Email != "ada@example.org" || user.EmailConfirmed {
		t.Fatalf("user = %+v", user)
	}
	got := identity.register
	if got.GetPassword() != "correct horse battery" || got.GetIdempotencyKey() != "key-1" || got.GetLocale() != "en" {
		t.Fatalf("identity received key %q, locale %q", got.GetIdempotencyKey(), got.GetLocale())
	}
	if strings.Contains(string(res.body), "correct horse") {
		t.Fatal("the password is in the response")
	}
}

func TestRegisterPicksTheEmailLanguage(t *testing.T) {
	for header, want := range map[string]string{
		"fr-CA,fr;q=0.9,en;q=0.8": "fr",
		"de,fr;q=0.5":             "fr",
		"en-GB":                   "en",
		"de":                      "en",
		"not a header;;":          "en",
	} {
		identity := &fakeIdentity{}
		post(t, identity, "/v1/auth/register", registerBody, map[string]string{"Accept-Language": header})
		if got := identity.register.GetLocale(); got != want {
			t.Errorf("Accept-Language %q: locale %q, want %q", header, got, want)
		}
	}
}

// A malformed address is identity's to refuse with a 422, not a parsing error.
func TestAMalformedEmailReachesIdentity(t *testing.T) {
	identity := &fakeIdentity{err: apperr.ToGRPC("area.identity", apperr.Invalid(
		apperr.Field{Pointer: "/email", Code: apperr.ValidationFormat, Message: "not an address"}))}
	res := post(t, identity, "/v1/auth/register", `{"email":"ada.@example.org","password":"correct horse battery"}`, nil)
	assertFieldError(t, res, "/email", "validation.format")
	if identity.register.GetEmail() != "ada.@example.org" {
		t.Fatalf("identity received %q", identity.register.GetEmail())
	}
}

func TestRegisterErrorsMatchContract(t *testing.T) {
	taken := apperr.Invalid(apperr.Field{Pointer: "/email", Code: apperr.AuthEmailTaken, Message: "taken"})
	res := post(t, &fakeIdentity{err: apperr.ToGRPC("area.identity", taken)}, "/v1/auth/register", registerBody, nil)
	assertFieldError(t, res, "/email", "auth.email_taken")

	for name, tt := range map[string]struct {
		err    error
		status int
		code   string
	}{
		"key reused":  {apperr.ToGRPC("area.identity", apperr.New(apperr.IdempotencyKeyReused, "reused")), http.StatusConflict, "idempotency.key_reused"},
		"in progress": {apperr.ToGRPC("area.identity", apperr.New(apperr.IdempotencyInProgress, "running")), http.StatusConflict, "idempotency.in_progress"},
		"no identity": {status.Error(codes.Unavailable, "connection refused"), http.StatusServiceUnavailable, "server.unavailable"},
	} {
		t.Run(name, func(t *testing.T) {
			res := post(t, &fakeIdentity{err: tt.err}, "/v1/auth/register", registerBody, nil)
			assertProblem(t, res, tt.status, tt.code)
		})
	}
}

func TestAnIdempotencyKeyThatIsNotUTF8IsRefused(t *testing.T) {
	identity := &fakeIdentity{}
	res := post(t, identity, "/v1/auth/register", registerBody, map[string]string{"Idempotency-Key": "\xff"})
	assertProblem(t, res, http.StatusBadRequest, "request.invalid")
	if identity.register != nil {
		t.Fatal("identity was called")
	}
}

func TestConfirmEmailMatchesContract(t *testing.T) {
	identity := &fakeIdentity{}
	res := post(t, identity, "/v1/auth/confirm", `{"token":"tok-123","password":"correct horse"}`, nil)
	if res.status != http.StatusNoContent || identity.confirm.GetToken() != "tok-123" || identity.confirm.GetPassword() != "correct horse" {
		t.Fatalf("status %d, token %q", res.status, identity.confirm.GetToken())
	}

	invalid := apperr.ToGRPC("area.identity", apperr.New(apperr.AuthInvalidConfirmationToken, "used"))
	res = post(t, &fakeIdentity{err: invalid}, "/v1/auth/confirm", `{"token":"tok-123","password":"correct horse"}`, nil)
	assertProblem(t, res, http.StatusUnprocessableEntity, "auth.invalid_confirmation_token")
}

func assertFieldError(t *testing.T, res response, field, code string) {
	t.Helper()
	assertProblem(t, res, http.StatusUnprocessableEntity, "request.validation_failed")
	var p httpapi.Problem
	if err := json.Unmarshal(res.body, &p); err != nil {
		t.Fatal(err)
	}
	if p.Errors == nil || len(*p.Errors) != 1 || (*p.Errors)[0].Field != field || (*p.Errors)[0].Code != code {
		t.Fatalf("errors of %s, want %s %s", res.body, field, code)
	}
}

// The session slides until sessionExpiry, and ends at sessionEnd at the latest.
const (
	sessionExpiry = "2026-12-20T12:00:00Z"
	sessionEnd    = "2027-02-18T12:00:00Z"
)

func account() *identityv1.User {
	return &identityv1.User{
		Id: "0198c0de-0000-7000-8000-000000000000", Email: "ada@example.org", EmailConfirmed: true,
		CreatedAt: timestamppb.New(time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)),
	}
}

func (f *fakeIdentity) Login(_ context.Context, in *identityv1.LoginRequest, _ ...grpc.CallOption) (*identityv1.LoginResponse, error) {
	f.login = in
	if f.err != nil {
		return nil, f.err
	}
	at, _ := time.Parse(time.RFC3339, sessionExpiry)
	end, _ := time.Parse(time.RFC3339, sessionEnd)
	if f.secondStep {
		methods := []string{"totp", "recovery_code"}
		if f.enrolment {
			methods = nil
		}
		return &identityv1.LoginResponse{User: account(), SecondStep: &identityv1.SecondStepChallenge{
			Challenge: "challenge-secret", Methods: methods, ExpiresAt: timestamppb.New(at), EnrolmentRequired: f.enrolment,
		}}, nil
	}
	f.live = map[string]bool{"session-secret": true}
	return &identityv1.LoginResponse{
		User: account(), SessionToken: "session-secret", ExpiresAt: timestamppb.New(at), MaxExpiresAt: timestamppb.New(end),
	}, nil
}

func (f *fakeIdentity) ValidateSession(_ context.Context, in *identityv1.ValidateSessionRequest, _ ...grpc.CallOption) (*identityv1.ValidateSessionResponse, error) {
	if !f.live[in.GetSessionToken()] {
		return nil, apperr.ToGRPC("area.identity", apperr.New(apperr.AuthUnauthenticated, "no live session"))
	}
	res := &identityv1.ValidateSessionResponse{User: account()}
	if f.passedAt != nil {
		res.SecondFactorAt = f.passedAt
	}
	return res, f.err
}

func (f *fakeIdentity) Logout(ctx context.Context, in *identityv1.LogoutRequest, _ ...grpc.CallOption) (*identityv1.LogoutResponse, error) {
	f.logoutUser, _ = authtoken.User(ctx)
	delete(f.live, in.GetSessionToken())
	return &identityv1.LogoutResponse{}, f.err
}

// reauthenticatedUntil is what the fake answers to a re-authentication.
const reauthenticatedUntil = "2026-12-13T12:10:00Z"

func (f *fakeIdentity) Reauthenticate(ctx context.Context, in *identityv1.ReauthenticateRequest, _ ...grpc.CallOption) (*identityv1.ReauthenticateResponse, error) {
	f.reauthenticate = in
	f.reauthUser, _ = authtoken.User(ctx)
	if f.reauthErr != nil {
		return nil, f.reauthErr
	}
	until, _ := time.Parse(time.RFC3339, reauthenticatedUntil)
	return &identityv1.ReauthenticateResponse{ReauthenticatedUntil: timestamppb.New(until)}, f.err
}

const reauthBody = `{"password":"correct horse battery"}`

func TestReauthenticateSendsTheSessionAndThePassword(t *testing.T) {
	identity := &fakeIdentity{live: map[string]bool{"live": true}}
	res := post(t, identity, "/v1/auth/reauthenticate", reauthBody, map[string]string{"Authorization": "Bearer live"})
	var body httpapi.Reauthentication
	if err := json.Unmarshal(res.body, &body); err != nil {
		t.Fatal(err)
	}
	if res.status != http.StatusOK || body.ReauthenticatedUntil.Format(time.RFC3339) != reauthenticatedUntil {
		t.Fatalf("status %d: %s", res.status, res.body)
	}
	got := identity.reauthenticate
	if got.GetSessionToken() != "live" || got.GetPassword() != "correct horse battery" {
		t.Fatal("identity did not receive the session and the password")
	}
	// identity refuses the method without the token of a user.
	if identity.reauthUser != account().GetId() {
		t.Fatalf("user of the call: %q", identity.reauthUser)
	}
}

func TestReauthenticateNeedsASession(t *testing.T) {
	identity := &fakeIdentity{}
	assertProblem(t, post(t, identity, "/v1/auth/reauthenticate", reauthBody, nil), http.StatusUnauthorized, "auth.unauthenticated")
	if identity.reauthenticate != nil {
		t.Fatal("identity was called")
	}
}

func loginBody(session string) string {
	return `{"email":"ada@example.org","password":"correct horse battery","session":"` + session + `"}`
}

// call sends a request without a body, with the headers given.
func call(t *testing.T, identity *fakeIdentity, method, path string, header map[string]string) response {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, nil)
	for name, value := range header {
		req.Header.Set(name, value)
	}
	return serveRequest(t, loadContract(t), newServer(fakeChecker{}, identity), req)
}

func TestTheWebSessionLivesInTheCookie(t *testing.T) {
	identity := &fakeIdentity{}
	res := post(t, identity, "/v1/auth/login", loginBody("cookie"), nil)
	if res.status != http.StatusOK {
		t.Fatalf("status %d: %s", res.status, res.body)
	}
	if strings.Contains(string(res.body), "session-secret") {
		t.Fatal("the token of a cookie session is in the body")
	}
	cookies := (&http.Response{Header: res.header}).Cookies()
	if len(cookies) != 1 {
		t.Fatalf("%d cookies", len(cookies))
	}
	c := cookies[0]
	if c.Name != "__Host-area_session" || c.Value != "session-secret" || c.Path != "/" || c.Domain != "" ||
		!c.Secure || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.Expires.UTC().Format(time.RFC3339) != sessionEnd {
		t.Fatalf("cookie attributes: %s", c.String()[strings.Index(c.String(), ";"):])
	}

	header := map[string]string{"Cookie": c.Name + "=" + c.Value}
	if res := call(t, identity, http.MethodGet, "/v1/auth/me", header); res.status != http.StatusOK {
		t.Fatalf("me: status %d: %s", res.status, res.body)
	}

	out := call(t, identity, http.MethodPost, "/v1/auth/logout", header)
	cleared := (&http.Response{Header: out.header}).Cookies()
	if out.status != http.StatusNoContent || len(cleared) != 1 || cleared[0].Value != "" || cleared[0].MaxAge >= 0 || !cleared[0].Secure {
		t.Fatalf("logout: status %d, Set-Cookie %q", out.status, out.header.Get("Set-Cookie"))
	}
	assertProblem(t, call(t, identity, http.MethodGet, "/v1/auth/me", header), http.StatusUnauthorized, "auth.unauthenticated")
}

func TestTheMobileSessionIsABearerToken(t *testing.T) {
	identity := &fakeIdentity{}
	res := post(t, identity, "/v1/auth/login", loginBody("bearer"), nil)
	var session httpapi.Session
	if err := json.Unmarshal(res.body, &session); err != nil {
		t.Fatal(err)
	}
	if res.status != http.StatusOK || session.Token == nil || *session.Token != "session-secret" || res.header.Get("Set-Cookie") != "" {
		t.Fatalf("status %d, Set-Cookie %q", res.status, res.header.Get("Set-Cookie"))
	}

	header := map[string]string{"Authorization": "bearer session-secret"}
	me := call(t, identity, http.MethodGet, "/v1/auth/me", header)
	var user httpapi.User
	if err := json.Unmarshal(me.body, &user); err != nil {
		t.Fatal(err)
	}
	if me.status != http.StatusOK || user.Email != "ada@example.org" {
		t.Fatalf("me: status %d: %s", me.status, me.body)
	}

	out := call(t, identity, http.MethodPost, "/v1/auth/logout", header)
	if out.status != http.StatusNoContent || out.header.Get("Set-Cookie") != "" {
		t.Fatalf("logout: status %d, Set-Cookie %q", out.status, out.header.Get("Set-Cookie"))
	}
	assertProblem(t, call(t, identity, http.MethodGet, "/v1/auth/me", header), http.StatusUnauthorized, "auth.unauthenticated")
	assertProblem(t, call(t, identity, http.MethodPost, "/v1/auth/logout", header), http.StatusUnauthorized, "auth.unauthenticated")
}

func TestTheAuthorizationHeaderWinsOverTheCookie(t *testing.T) {
	identity := &fakeIdentity{live: map[string]bool{"from-cookie": true}}
	header := map[string]string{"Cookie": "__Host-area_session=from-cookie", "Authorization": "Bearer closed"}
	assertProblem(t, call(t, identity, http.MethodGet, "/v1/auth/me", header), http.StatusUnauthorized, "auth.unauthenticated")
}

func TestARequestWithoutASessionIsUnauthenticated(t *testing.T) {
	// The fake does not marshal its requests: this session would be found if the
	// gateway sent its token.
	for name, header := range map[string]map[string]string{
		"nothing":       nil,
		"empty bearer":  {"Authorization": "Bearer "},
		"basic":         {"Authorization": "Basic YWRhOnB3"},
		"other cookie":  {"Cookie": "area_session=x"},
		"unknown token": {"Authorization": "Bearer unknown"},
		"not UTF-8":     {"Authorization": "Bearer \xff"},
	} {
		t.Run(name, func(t *testing.T) {
			identity := &fakeIdentity{live: map[string]bool{"\xff": true}}
			assertProblem(t, call(t, identity, http.MethodGet, "/v1/auth/me", header), http.StatusUnauthorized, "auth.unauthenticated")
		})
	}
}

// The user in the context is what the client interceptor signs.
func TestTheCallsOfASignedInRequestCarryItsUser(t *testing.T) {
	identity := &fakeIdentity{live: map[string]bool{"live": true}}
	call(t, identity, http.MethodPost, "/v1/auth/logout", map[string]string{"Authorization": "Bearer live"})
	if identity.logoutUser != account().GetId() {
		t.Fatalf("user of the call: %q", identity.logoutUser)
	}
}

func TestAnUnreachableIdentityIsNotAnInvalidSession(t *testing.T) {
	identity := &fakeIdentity{live: map[string]bool{"live": true}, err: status.Error(codes.Unavailable, "connection refused")}
	res := call(t, identity, http.MethodGet, "/v1/workflows", map[string]string{"Authorization": "Bearer live"})
	assertProblem(t, res, http.StatusServiceUnavailable, "server.unavailable")
}

func TestLoginRefusesAnUnknownSessionKindBeforeOpeningASession(t *testing.T) {
	for kind, code := range map[string]string{"": "validation.required", "jwt": "validation.invalid"} {
		identity := &fakeIdentity{}
		assertFieldError(t, post(t, identity, "/v1/auth/login", loginBody(kind), nil), "/session", code)
		if identity.login != nil {
			t.Fatalf("session %q: identity was called", kind)
		}
	}
}

func TestLoginErrorsMatchContract(t *testing.T) {
	for name, tt := range map[string]struct {
		code   apperr.Code
		status int
	}{
		"wrong credentials": {apperr.AuthInvalidCredentials, http.StatusUnauthorized},
		"not confirmed":     {apperr.AuthEmailNotConfirmed, http.StatusForbidden},
	} {
		t.Run(name, func(t *testing.T) {
			identity := &fakeIdentity{err: apperr.ToGRPC("area.identity", apperr.New(tt.code, "refused"))}
			res := post(t, identity, "/v1/auth/login", loginBody("cookie"), nil)
			assertProblem(t, res, tt.status, string(tt.code))
			if res.header.Get("Set-Cookie") != "" {
				t.Fatal("a refused login sets a cookie")
			}
		})
	}
}

// An HTML form of another site can post text/plain without a preflight.
func TestABodyThatIsNotJSONIsRefused(t *testing.T) {
	for _, contentType := range []string{"text/plain", "application/x-www-form-urlencoded", ""} {
		identity := &fakeIdentity{}
		res := post(t, identity, "/v1/auth/login", loginBody("cookie"), map[string]string{"Content-Type": contentType})
		assertProblem(t, res, http.StatusBadRequest, "request.invalid")
		if identity.login != nil || res.header.Get("Set-Cookie") != "" {
			t.Fatalf("Content-Type %q reached identity", contentType)
		}
	}
	res := post(t, &fakeIdentity{}, "/v1/auth/login", loginBody("cookie"), map[string]string{"Content-Type": "application/json; charset=utf-8"})
	if res.status != http.StatusOK {
		t.Fatalf("status %d: %s", res.status, res.body)
	}
}
