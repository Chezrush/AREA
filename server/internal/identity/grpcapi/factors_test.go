package grpcapi_test

import (
	"context"
	"log/slog"
	"slices"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/Chezrush/AREA/authkit/secondfactor/totp"

	identityv1 "github.com/Chezrush/AREA/server/gen/area/identity/v1"
	"github.com/Chezrush/AREA/server/internal/identity/app"
	"github.com/Chezrush/AREA/server/internal/identity/grpcapi"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

var enabledSince = time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)

func (a *accounts) Factors(_ context.Context, token string) (app.Factors, error) {
	a.given = []string{token}
	return app.Factors{TOTP: totp.Status{Enabled: true, Since: enabledSince}, RecoveryCodes: 9}, a.err
}

func (a *accounts) StartTOTPEnrolment(_ context.Context, token string) (totp.Enrolment, error) {
	a.given = []string{token}
	return totp.Enrolment{URI: "otpauth://x", Secret: "secret"}, a.err
}

func (a *accounts) ConfirmTOTPEnrolment(_ context.Context, token, code string) ([]string, error) {
	a.given = []string{token, code}
	return []string{"one"}, a.err
}

func (a *accounts) DisableTOTP(_ context.Context, token string) error {
	a.given = []string{token}
	return a.err
}

func (a *accounts) RegenerateRecoveryCodes(_ context.Context, token string) ([]string, error) {
	a.given = []string{token}
	return []string{"two"}, a.err
}

func TestTheFactorCallsMapTheirValuesAndRefusals(t *testing.T) {
	ctx := t.Context()
	fake := &accounts{}
	server := grpcapi.New(fake, slog.New(slog.DiscardHandler))

	factors, err := server.GetFactors(ctx, &identityv1.GetFactorsRequest{SessionToken: "s"})
	if err != nil || !factors.GetTotpEnabled() || !factors.GetTotpEnabledAt().AsTime().Equal(enabledSince) || factors.GetRecoveryCodesRemaining() != 9 {
		t.Fatalf("GetFactors() = %v, %v", factors, err)
	}
	started, err := server.StartTotpEnrolment(ctx, &identityv1.StartTotpEnrolmentRequest{SessionToken: "s"})
	if err != nil || started.GetUri() != "otpauth://x" || started.GetSecret() != "secret" {
		t.Fatalf("StartTotpEnrolment() failed: %v", err)
	}
	confirmed, err := server.ConfirmTotpEnrolment(ctx, &identityv1.ConfirmTotpEnrolmentRequest{SessionToken: "s", Code: "123456"})
	if err != nil || !slices.Equal(confirmed.GetRecoveryCodes(), []string{"one"}) || !slices.Equal(fake.given, []string{"s", "123456"}) {
		t.Fatalf("ConfirmTotpEnrolment() failed: %v", err)
	}
	if _, err := server.DisableTotp(ctx, &identityv1.DisableTotpRequest{SessionToken: "s"}); err != nil {
		t.Fatal(err)
	}
	regenerated, err := server.RegenerateRecoveryCodes(ctx, &identityv1.RegenerateRecoveryCodesRequest{SessionToken: "s"})
	if err != nil || !slices.Equal(regenerated.GetRecoveryCodes(), []string{"two"}) {
		t.Fatalf("RegenerateRecoveryCodes() failed: %v", err)
	}

	fake.err = apperr.New(apperr.AuthFactorNotEnabled, "refused")
	for name, call := range map[string]func() error{
		"get": func() error { _, err := server.GetFactors(ctx, &identityv1.GetFactorsRequest{}); return err },
		"start": func() error {
			_, err := server.StartTotpEnrolment(ctx, &identityv1.StartTotpEnrolmentRequest{})
			return err
		},
		"confirm": func() error {
			_, err := server.ConfirmTotpEnrolment(ctx, &identityv1.ConfirmTotpEnrolmentRequest{})
			return err
		},
		"disable": func() error { _, err := server.DisableTotp(ctx, &identityv1.DisableTotpRequest{}); return err },
		"regenerate": func() error {
			_, err := server.RegenerateRecoveryCodes(ctx, &identityv1.RegenerateRecoveryCodesRequest{})
			return err
		},
	} {
		if err := call(); status.Code(err) != codes.FailedPrecondition || apperr.From(err).Code != apperr.AuthFactorNotEnabled {
			t.Errorf("%s: %v", name, err)
		}
	}
}
