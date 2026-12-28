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

const (
	passkeyID           = "0198c0de-0000-7000-8000-000000000001"                                                                //nolint:gosec // G101: an identifier, not a credential
	registerPasskeyBody = `{"name":"Laptop","credential":{"id":"abc","type":"public-key","response":{"clientDataJSON":"e30"}}}` //nolint:gosec // G101: a made-up answer of an authenticator
)

func storedPasskey() *identityv1.Passkey {
	at := timestamppb.New(time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC))
	return &identityv1.Passkey{Id: passkeyID, Name: "Laptop", CreatedAt: at, LastUsedAt: at, Synced: true}
}

func (f *fakeIdentity) BeginPasskeyRegistration(ctx context.Context, in *identityv1.BeginPasskeyRegistrationRequest, _ ...grpc.CallOption) (*identityv1.BeginPasskeyRegistrationResponse, error) {
	if err := f.factorCall(ctx, in.GetSessionToken()); err != nil {
		return nil, err
	}
	return &identityv1.BeginPasskeyRegistrationResponse{
		OptionsJson: []byte(`{"challenge":"Y2hhbGxlbmdl","rp":{"id":"localhost"}}`), ExpiresAt: storedPasskey().GetCreatedAt(),
	}, nil
}

func (f *fakeIdentity) RegisterPasskey(ctx context.Context, in *identityv1.RegisterPasskeyRequest, _ ...grpc.CallOption) (*identityv1.RegisterPasskeyResponse, error) {
	f.passkeyRequest = in
	if err := f.factorCall(ctx, in.GetSessionToken()); err != nil {
		return nil, err
	}
	return &identityv1.RegisterPasskeyResponse{Passkey: storedPasskey(), RecoveryCodes: []string{"IIII-JJJJ-KKKK-LLLL"}}, nil
}

func (f *fakeIdentity) RenamePasskey(ctx context.Context, in *identityv1.RenamePasskeyRequest, _ ...grpc.CallOption) (*identityv1.RenamePasskeyResponse, error) {
	f.passkeyRequest = in
	return &identityv1.RenamePasskeyResponse{}, f.factorCall(ctx, in.GetSessionToken())
}

func (f *fakeIdentity) DeletePasskey(ctx context.Context, in *identityv1.DeletePasskeyRequest, _ ...grpc.CallOption) (*identityv1.DeletePasskeyResponse, error) {
	f.passkeyRequest = in
	return &identityv1.DeletePasskeyResponse{}, f.factorCall(ctx, in.GetSessionToken())
}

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
		Passkeys: []*identityv1.Passkey{storedPasskey()},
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
		{http.MethodGet, "/v1/auth/factors", "", 200, `"passkeys":[{"createdAt":"2026-12-29T12:00:00Z","id":"` + passkeyID + `","lastUsedAt":"2026-12-29T12:00:00Z","name":"Laptop","synced":true}]`},
		{http.MethodPost, "/v1/auth/factors/passkeys/options", "", 200, `"publicKey":{"challenge":"Y2hhbGxlbmdl","rp":{"id":"localhost"}}`},
		{http.MethodPost, "/v1/auth/factors/passkeys", registerPasskeyBody, 201, `"recoveryCodes":["IIII-JJJJ-KKKK-LLLL"]`},
		{http.MethodPatch, "/v1/auth/factors/passkeys/" + passkeyID, `{"name":"Desk"}`, 204, ""},
		{http.MethodDelete, "/v1/auth/factors/passkeys/" + passkeyID, "", 204, ""},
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
		switch sent := identity.passkeyRequest.(type) {
		case *identityv1.RegisterPasskeyRequest:
			if sent.GetName() != "Laptop" || !strings.Contains(string(sent.GetCredentialJson()), `"clientDataJSON":"e30"`) {
				t.Errorf("identity received the passkey %q %s", sent.GetName(), sent.GetCredentialJson())
			}
		case *identityv1.RenamePasskeyRequest:
			if sent.GetPasskeyId() != passkeyID || sent.GetName() != "Desk" {
				t.Errorf("identity received the rename %v", sent)
			}
		case *identityv1.DeletePasskeyRequest:
			if sent.GetPasskeyId() != passkeyID {
				t.Errorf("identity received the removal of %q", sent.GetPasskeyId())
			}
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
