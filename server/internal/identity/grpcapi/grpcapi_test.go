package grpcapi_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"
	"uuid"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	identityv1 "github.com/Chezrush/AREA/server/gen/area/identity/v1"
	"github.com/Chezrush/AREA/server/internal/identity/app"
	"github.com/Chezrush/AREA/server/internal/identity/grpcapi"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

type accounts struct {
	got  app.Registration
	user app.User
	err  error
}

func (a *accounts) Register(_ context.Context, r app.Registration) (app.User, error) {
	a.got = r
	return a.user, a.err
}

func (a *accounts) ConfirmEmail(context.Context, string) error { return a.err }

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
