package grpcapi_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"
	"uuid"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/Chezrush/AREA/authkit/principal"
	"github.com/Chezrush/AREA/authkit/secondfactor"

	identityv1 "github.com/Chezrush/AREA/server/gen/area/identity/v1"
	"github.com/Chezrush/AREA/server/internal/identity/app"
	"github.com/Chezrush/AREA/server/internal/identity/grpcapi"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

type accounts struct {
	got        app.Registration
	given      []string // the values of the last session call
	backOffice bool     // what the last Login asked for
	user       app.User
	session    app.Session
	err        error
}

func (a *accounts) Register(_ context.Context, r app.Registration) (app.User, error) {
	a.got = r
	return a.user, a.err
}

func (a *accounts) ConfirmEmail(context.Context, string, string) error { return a.err }

func (a *accounts) RequestPasswordReset(_ context.Context, email, locale string) error {
	a.given = []string{email, locale}
	return a.err
}

func (a *accounts) ResetPassword(_ context.Context, token, password string) (app.User, error) {
	a.given = []string{token, password}
	return a.user, a.err
}

func (a *accounts) Login(_ context.Context, email, password string, backOffice bool) (app.Session, error) {
	a.given = []string{email, password}
	a.backOffice = backOffice
	return a.session, a.err
}

func (a *accounts) CompleteSecondStep(_ context.Context, challenge, method string, proof secondfactor.Proof) (app.Session, error) {
	a.given = []string{challenge, method, proof.Code + string(proof.Assertion)}
	return a.session, a.err
}

func (a *accounts) ValidateSession(_ context.Context, token string) (app.Session, error) {
	a.given = []string{token}
	return a.session, a.err
}

func (a *accounts) Logout(_ context.Context, token string) error {
	a.given = []string{token}
	return a.err
}

func (a *accounts) Reauthenticate(_ context.Context, token, password string) (time.Time, error) {
	a.given = []string{token, password}
	return a.session.ExpiresAt, a.err
}

func TestTheSecondStepMapsTheChallengeAndTheSession(t *testing.T) {
	expires := time.Date(2026, 12, 29, 12, 5, 0, 0, time.UTC)
	userID := uuid.NewV7()
	fake := &accounts{session: app.Session{User: app.User{ID: userID}, SecondStep: &secondfactor.Challenge{Token: "c", Methods: []string{"totp"}, ExpiresAt: expires}}}
	server := grpcapi.New(fake, slog.New(slog.DiscardHandler))

	login, err := server.Login(t.Context(), &identityv1.LoginRequest{})
	second := login.GetSecondStep()
	if err != nil || login.GetSessionToken() != "" || login.GetUser().GetId() != userID.String() || second.GetChallenge() != "c" ||
		!slices.Equal(second.GetMethods(), []string{"totp"}) || !second.GetExpiresAt().AsTime().Equal(expires) {
		t.Fatalf("Login() = %v, %v", login, err)
	}
	fake.session = app.Session{User: app.User{ID: uuid.NewV7()}, Token: "secret", ExpiresAt: expires, MaxExpiresAt: expires}
	request := &identityv1.CompleteSecondStepRequest{Challenge: "c", Method: "totp", Code: "123456"}
	done, err := server.CompleteSecondStep(t.Context(), request)
	if err != nil || done.GetSessionToken() != "secret" || done.GetUser().GetId() != fake.session.User.ID.String() ||
		!slices.Equal(fake.given, []string{"c", "totp", "123456"}) {
		t.Fatalf("CompleteSecondStep() failed: %v", err)
	}
	fake.err = apperr.New(apperr.AuthChallengeExpired, "over")
	_, err = server.CompleteSecondStep(t.Context(), request)
	if status.Code(err) != codes.Unauthenticated || apperr.From(err).Code != apperr.AuthChallengeExpired {
		t.Fatalf("CompleteSecondStep() = %v", err)
	}
}

func TestReauthenticateMapsTheProofAndItsRefusals(t *testing.T) {
	until := time.Date(2026, 12, 29, 12, 10, 0, 0, time.UTC)
	fake := &accounts{session: app.Session{ExpiresAt: until}}
	server := grpcapi.New(fake, slog.New(slog.DiscardHandler))
	request := &identityv1.ReauthenticateRequest{SessionToken: "one", Proof: &identityv1.ReauthenticateRequest_Password{Password: "pw"}}

	res, err := server.Reauthenticate(t.Context(), request)
	if err != nil || !res.GetReauthenticatedUntil().AsTime().Equal(until) || !slices.Equal(fake.given, []string{"one", "pw"}) {
		t.Fatalf("Reauthenticate() = %v, %v", res, err)
	}
	for code, want := range map[apperr.Code]codes.Code{
		apperr.AuthInvalidCredentials:       codes.Unauthenticated,
		apperr.AuthReauthenticationRequired: codes.PermissionDenied,
	} {
		fake.err = apperr.New(code, "refused")
		_, err = server.Reauthenticate(t.Context(), request)
		if status.Code(err) != want || apperr.From(err).Code != code {
			t.Fatalf("Reauthenticate() = %v, want %s", err, code)
		}
	}
}

func TestRegisterMapsTheRequestAndTheUser(t *testing.T) {
	created := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	fake := &accounts{user: app.User{ID: uuid.NewV7(), Email: "ada@example.org", CreatedAt: created}}
	server := grpcapi.New(fake, slog.New(slog.DiscardHandler))

	res, err := server.Register(t.Context(), &identityv1.RegisterRequest{
		Email: "ada@example.org", Password: "correct horse battery", IdempotencyKey: "k", Locale: "fr",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := app.Registration{Email: "ada@example.org", Password: "correct horse battery", IdempotencyKey: "k", Locale: "fr"}
	if fake.got != want {
		t.Fatalf("app received %+v", fake.got)
	}
	u := res.GetUser()
	if u.GetId() != fake.user.ID.String() || u.GetEmailConfirmed() || !u.GetCreatedAt().AsTime().Equal(created) {
		t.Fatalf("user = %v", u)
	}
}

func TestErrorsCarryTheirReason(t *testing.T) {
	logs := &bytes.Buffer{}
	logger := slog.New(slog.NewJSONHandler(logs, nil))

	server := grpcapi.New(&accounts{err: apperr.Invalid(apperr.Field{Pointer: "/email", Code: apperr.AuthEmailTaken})}, logger)
	_, err := server.Register(t.Context(), &identityv1.RegisterRequest{})
	st := status.Convert(err)
	var reason, domain, field string
	for _, detail := range st.Details() {
		switch d := detail.(type) {
		case *errdetails.ErrorInfo:
			reason, domain = d.GetReason(), d.GetDomain()
		case *errdetails.BadRequest:
			field = d.GetFieldViolations()[0].GetField() + " " + d.GetFieldViolations()[0].GetReason()
		}
	}
	if st.Code() != codes.InvalidArgument || reason != "request.validation_failed" || domain != "area.identity" || field != "/email auth.email_taken" {
		t.Fatalf("status %v, reason %q, domain %q, field %q", st.Code(), reason, domain, field)
	}
	if logs.Len() != 0 {
		t.Fatalf("an expected refusal is logged: %s", logs)
	}

	server = grpcapi.New(&accounts{err: errors.New("database is gone")}, logger)
	_, err = server.ConfirmEmail(t.Context(), &identityv1.ConfirmEmailRequest{Token: "t"})
	st = status.Convert(err)
	if st.Code() != codes.Internal || strings.Contains(st.Message(), "database") {
		t.Fatalf("status %v %q", st.Code(), st.Message())
	}
	if !strings.Contains(logs.String(), "database is gone") {
		t.Fatalf("the cause is not logged: %s", logs)
	}
}

func TestSessionMethodsMapTheirValues(t *testing.T) {
	expires := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	fake := &accounts{session: app.Session{
		User: app.User{ID: uuid.NewV7(), Email: "ada@example.org", Confirmed: true}, Token: "secret", ExpiresAt: expires,
		MaxExpiresAt: expires.AddDate(0, 2, 0), Level: 1,
	}}
	server := grpcapi.New(fake, slog.New(slog.DiscardHandler))

	login, err := server.Login(t.Context(), &identityv1.LoginRequest{Email: "ada@example.org", Password: "pw"})
	if err != nil || login.GetSessionToken() != "secret" || !login.GetExpiresAt().AsTime().Equal(expires) ||
		login.GetUser().GetId() != fake.session.User.ID.String() || !login.GetUser().GetEmailConfirmed() ||
		!login.GetMaxExpiresAt().AsTime().Equal(fake.session.MaxExpiresAt) {
		t.Fatalf("Login() = %v, %v", login, err)
	}
	if !slices.Equal(fake.given, []string{"ada@example.org", "pw"}) {
		t.Fatalf("app received %d values", len(fake.given))
	}

	valid, err := server.ValidateSession(t.Context(), &identityv1.ValidateSessionRequest{SessionToken: "one"})
	if err != nil || valid.GetUser().GetEmail() != "ada@example.org" || !valid.GetExpiresAt().AsTime().Equal(expires) || !slices.Equal(fake.given, []string{"one"}) {
		t.Fatalf("ValidateSession() = %v, %v", valid, err)
	}
	if valid.GetAssuranceLevel() != 1 || valid.GetSecondFactorAt() != nil {
		t.Fatalf("level %d, second factor at %v", valid.GetAssuranceLevel(), valid.GetSecondFactorAt())
	}
	fake.session.Level, fake.session.SecondFactorAt = 2, expires
	valid, err = server.ValidateSession(t.Context(), &identityv1.ValidateSessionRequest{SessionToken: "one"})
	if err != nil || valid.GetAssuranceLevel() != 2 || !valid.GetSecondFactorAt().AsTime().Equal(expires) {
		t.Fatalf("ValidateSession() = %v, %v", valid, err)
	}

	if fake.backOffice || valid.GetBackOffice() || len(valid.GetPlatformRoles()) != 0 {
		t.Fatalf("a session of the product reads as %v", valid)
	}
	fake.session.BackOffice, fake.session.Roles = true, []principal.Role{principal.Admin, principal.Support}
	login, err = server.Login(t.Context(), &identityv1.LoginRequest{BackOffice: true})
	if err != nil || !fake.backOffice {
		t.Fatalf("Login() = %v, %v", login, err)
	}
	valid, err = server.ValidateSession(t.Context(), &identityv1.ValidateSessionRequest{SessionToken: "one"})
	if err != nil || !valid.GetBackOffice() || !slices.Equal(valid.GetPlatformRoles(), []string{"admin", "support"}) {
		t.Fatalf("ValidateSession() = %v, %v", valid, err)
	}
	done, err := server.CompleteSecondStep(t.Context(), &identityv1.CompleteSecondStepRequest{})
	if err != nil || !done.GetBackOffice() {
		t.Fatalf("CompleteSecondStep() = %v, %v", done.GetBackOffice(), err)
	}

	if _, err := server.Logout(t.Context(), &identityv1.LogoutRequest{SessionToken: "two"}); err != nil || !slices.Equal(fake.given, []string{"two"}) {
		t.Fatalf("Logout(): %v", err)
	}

	fake.err = apperr.New(apperr.AuthEmailNotConfirmed, "not confirmed")
	_, err = server.Login(t.Context(), &identityv1.LoginRequest{})
	if status.Code(err) != codes.PermissionDenied {
		t.Fatalf("Login() code = %v", status.Code(err))
	}
}

func TestThePasswordResetRelaysTheCallAndItsRefusal(t *testing.T) {
	fake := &accounts{user: app.User{ID: uuid.NewV7(), Email: "ada@example.org"}}
	server := grpcapi.New(fake, slog.New(slog.DiscardHandler))

	_, err := server.RequestPasswordReset(t.Context(), &identityv1.RequestPasswordResetRequest{Email: "ada@example.org", Locale: "fr"})
	if err != nil || !slices.Equal(fake.given, []string{"ada@example.org", "fr"}) {
		t.Fatalf("RequestPasswordReset() = %v, given %v", err, fake.given)
	}
	res, err := server.ResetPassword(t.Context(), &identityv1.ResetPasswordRequest{Token: "t", Password: "p"})
	if err != nil || res.GetUser().GetEmail() != "ada@example.org" || !slices.Equal(fake.given, []string{"t", "p"}) {
		t.Fatalf("ResetPassword() = %v, %v", res, err)
	}
	fake.err = apperr.New(apperr.AuthInvalidResetToken, "over")
	_, err = server.ResetPassword(t.Context(), &identityv1.ResetPasswordRequest{})
	if status.Code(err) != codes.InvalidArgument || apperr.From(err).Code != apperr.AuthInvalidResetToken {
		t.Fatalf("ResetPassword() = %v", err)
	}
	_, err = server.RequestPasswordReset(t.Context(), &identityv1.RequestPasswordResetRequest{})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("RequestPasswordReset() = %v", err)
	}
}
