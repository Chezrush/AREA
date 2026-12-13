package httpapi_test

import (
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
)

// fakeIdentity records the last request and answers err, or a created user.
type fakeIdentity struct {
	register *identityv1.RegisterRequest
	confirm  *identityv1.ConfirmEmailRequest
	err      error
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

const registerBody = `{"email":"ada@example.org","password":"correct horse battery"}`

func post(t *testing.T, identity *fakeIdentity, path, body string, header map[string]string) response {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for name, value := range header {
		req.Header.Set(name, value)
	}
	return serveRequest(t, loadContract(t), httpapi.NewServer(fakeChecker{}, identity, time.Second), req)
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
	res := post(t, identity, "/v1/auth/register", `{"email":"ada","password":"correct horse battery"}`, nil)
	assertFieldError(t, res, "/email", "validation.format")
	if identity.register.GetEmail() != "ada" {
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
	res := post(t, identity, "/v1/auth/confirm", `{"token":"tok-123"}`, nil)
	if res.status != http.StatusNoContent || identity.confirm.GetToken() != "tok-123" {
		t.Fatalf("status %d, token %q", res.status, identity.confirm.GetToken())
	}

	invalid := apperr.ToGRPC("area.identity", apperr.New(apperr.AuthInvalidConfirmationToken, "used"))
	res = post(t, &fakeIdentity{err: invalid}, "/v1/auth/confirm", `{"token":"tok-123"}`, nil)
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
