package grpcapi_test

import (
	"context"
	"log/slog"
	"slices"
	"testing"

	"google.golang.org/grpc/status"

	"github.com/Chezrush/AREA/authkit/secondfactor/totp"

	identityv1 "github.com/Chezrush/AREA/server/gen/area/identity/v1"
	"github.com/Chezrush/AREA/server/internal/identity/app"
	"github.com/Chezrush/AREA/server/internal/identity/grpcapi"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

func (a *accounts) StartStaffEnrolment(_ context.Context, challenge, emailCode string) (totp.Enrolment, error) {
	a.given = []string{challenge, emailCode}
	return totp.Enrolment{URI: "otpauth://totp/AREA", Secret: "SECRET"}, a.err
}

func (a *accounts) ConfirmStaffEnrolment(_ context.Context, challenge, code string) (app.Session, []string, error) {
	a.given = []string{challenge, code}
	return app.Session{Token: "session-secret"}, []string{"AAAA"}, a.err
}

func TestTheStaffEnrollmentMapsItsValuesAndRefusals(t *testing.T) {
	ctx := t.Context()
	fake := &accounts{}
	server := grpcapi.New(fake, slog.New(slog.DiscardHandler))
	start := &identityv1.StartStaffEnrolmentRequest{Challenge: "c", Code: "123456"}
	confirm := &identityv1.ConfirmStaffEnrolmentRequest{Challenge: "c", Code: "654321"}

	started, err := server.StartStaffEnrolment(ctx, start)
	if err != nil || started.GetSecret() != "SECRET" || started.GetUri() == "" || !slices.Equal(fake.given, []string{"c", "123456"}) {
		t.Fatalf("StartStaffEnrolment() = %v", err)
	}
	done, err := server.ConfirmStaffEnrolment(ctx, confirm)
	if err != nil || done.GetSessionToken() != "session-secret" || !slices.Equal(done.GetRecoveryCodes(), []string{"AAAA"}) ||
		!slices.Equal(fake.given, []string{"c", "654321"}) {
		t.Fatalf("ConfirmStaffEnrolment() = %v", err)
	}

	fake.err = apperr.New(apperr.AuthChallengeExpired, "over")
	_, startErr := server.StartStaffEnrolment(ctx, start)
	_, confirmErr := server.ConfirmStaffEnrolment(ctx, confirm)
	for _, err := range []error{startErr, confirmErr} {
		if _, ok := status.FromError(err); !ok || apperr.From(err).Code != apperr.AuthChallengeExpired {
			t.Fatalf("error = %v", err)
		}
	}
}
