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
	"google.golang.org/protobuf/types/known/timestamppb"

	identityv1 "github.com/Chezrush/AREA/server/gen/area/identity/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/authtoken"
)

var otpSecret = strings.Repeat("JBSWY3DP", 4)

func (f *fakeIdentity) factorCall(ctx context.Context, token string) error {
	f.factorToken = token
	f.factorUser, _ = authtoken.User(ctx)
	return f.factorErr
}

func (f *fakeIdentity) GetFactors(ctx context.Context, in *identityv1.GetFactorsRequest, _ ...grpc.CallOption) (*identityv1.GetFactorsResponse, error) {
	if err := f.factorCall(ctx, in.GetSessionToken()); err != nil {
		return nil, err
	}
	return &identityv1.GetFactorsResponse{
		TotpEnabled: true, TotpEnabledAt: timestamppb.New(time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)), RecoveryCodesRemaining: 9, SecondStepEnabled: true,
	}, nil
}

func (f *fakeIdentity) StartTotpEnrolment(ctx context.Context, in *identityv1.StartTotpEnrolmentRequest, _ ...grpc.CallOption) (*identityv1.StartTotpEnrolmentResponse, error) {
	if err := f.factorCall(ctx, in.GetSessionToken()); err != nil {
		return nil, err
	}
	return &identityv1.StartTotpEnrolmentResponse{Uri: "otpauth://totp/AREA:ada@example.org?secret=" + otpSecret, Secret: otpSecret}, nil
}

func (f *fakeIdentity) ConfirmTotpEnrolment(ctx context.Context, in *identityv1.ConfirmTotpEnrolmentRequest, _ ...grpc.CallOption) (*identityv1.ConfirmTotpEnrolmentResponse, error) {
	f.confirmCode = in.GetCode()
	if err := f.factorCall(ctx, in.GetSessionToken()); err != nil {
		return nil, err
	}
	return &identityv1.ConfirmTotpEnrolmentResponse{RecoveryCodes: []string{"AAAA-BBBB-CCCC-DDDD"}}, nil
}

func (f *fakeIdentity) DisableTotp(ctx context.Context, in *identityv1.DisableTotpRequest, _ ...grpc.CallOption) (*identityv1.DisableTotpResponse, error) {
	return &identityv1.DisableTotpResponse{}, f.factorCall(ctx, in.GetSessionToken())
}

func (f *fakeIdentity) RegenerateRecoveryCodes(ctx context.Context, in *identityv1.RegenerateRecoveryCodesRequest, _ ...grpc.CallOption) (*identityv1.RegenerateRecoveryCodesResponse, error) {
	if err := f.factorCall(ctx, in.GetSessionToken()); err != nil {
		return nil, err
	}
	return &identityv1.RegenerateRecoveryCodesResponse{RecoveryCodes: []string{"EEEE-FFFF-GGGG-HHHH"}}, nil
}

// Every route gives identity the session and the user of the request; only the start of an
// enrolment answers the secret.
func TestTheFactorRoutesMatchContract(t *testing.T) {
	for _, c := range []struct {
		method, path, body string
		status             int
		want               string
	}{
		{http.MethodGet, "/v1/auth/factors", "", 200, `{"recoveryCodes":{"remaining":9},"totp":{"enabled":true,"enabledAt":"2026-12-29T12:00:00Z"}}`},
		{http.MethodPost, "/v1/auth/factors/totp", "", 200, otpSecret},
		{http.MethodPost, "/v1/auth/factors/totp/confirm", `{"code":"123 456"}`, 200, `{"recoveryCodes":["AAAA-BBBB-CCCC-DDDD"]}`},
		{http.MethodDelete, "/v1/auth/factors/totp", "", 204, ""},
		{http.MethodPost, "/v1/auth/factors/recovery-codes", "", 200, `{"recoveryCodes":["EEEE-FFFF-GGGG-HHHH"]}`},
	} {
		identity := &fakeIdentity{live: map[string]bool{"live": true}}
		req := httptest.NewRequestWithContext(t.Context(), c.method, c.path, strings.NewReader(c.body))
		req.Header.Set("Authorization", "Bearer live")
		if c.body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		res := serveRequest(t, loadContract(t), newServer(fakeChecker{}, identity), req)
		if res.status != c.status || !strings.Contains(string(res.body), c.want) {
			t.Errorf("%s %s = %d %s", c.method, c.path, res.status, res.body)
		}
		if identity.factorToken != "live" || identity.factorUser != account().GetId() {
			t.Errorf("%s %s: identity received the session %q of %q", c.method, c.path, identity.factorToken, identity.factorUser)
		}
		if c.path == "/v1/auth/factors/totp/confirm" && identity.confirmCode != "123 456" {
			t.Errorf("code %q", identity.confirmCode)
		}
		if c.want != otpSecret && strings.Contains(string(res.body), otpSecret) {
			t.Errorf("%s %s: the secret is in the response", c.method, c.path)
		}
	}
}

// The detail of a problem never quotes the code that was sent.
func TestAWrongSecondStepCodeIsNotEchoed(t *testing.T) {
	identity := &fakeIdentity{
		live:      map[string]bool{"live": true},
		factorErr: apperr.ToGRPC("area.identity", apperr.New(apperr.AuthInvalidSecondStep, "wrong")),
	}
	res := post(t, identity, "/v1/auth/factors/totp/confirm", `{"code":"987654"}`, map[string]string{"Authorization": "Bearer live"})
	assertProblem(t, res, http.StatusUnauthorized, "auth.invalid_second_step")
	var body map[string]any
	if err := json.Unmarshal(res.body, &body); err != nil || strings.Contains(string(res.body), "987654") {
		t.Fatalf("body %s, %v", res.body, err)
	}
}
