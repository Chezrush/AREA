package httpapi

import (
	"context"

	"google.golang.org/grpc"

	identityv1 "github.com/Chezrush/AREA/server/gen/area/identity/v1"
	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

// IdentityFactors is the part of the identity service about the second factor.
type IdentityFactors interface {
	IdentityPasskeys
	GetFactors(ctx context.Context, in *identityv1.GetFactorsRequest, opts ...grpc.CallOption) (*identityv1.GetFactorsResponse, error)
	StartTotpEnrolment(ctx context.Context, in *identityv1.StartTotpEnrolmentRequest, opts ...grpc.CallOption) (*identityv1.StartTotpEnrolmentResponse, error)
	ConfirmTotpEnrolment(ctx context.Context, in *identityv1.ConfirmTotpEnrolmentRequest, opts ...grpc.CallOption) (*identityv1.ConfirmTotpEnrolmentResponse, error)
	DisableTotp(ctx context.Context, in *identityv1.DisableTotpRequest, opts ...grpc.CallOption) (*identityv1.DisableTotpResponse, error)
	RegenerateRecoveryCodes(ctx context.Context, in *identityv1.RegenerateRecoveryCodesRequest, opts ...grpc.CallOption) (*identityv1.RegenerateRecoveryCodesResponse, error)
}

// identityCall bounds a call to identity and gives the session token of the request.
func (s *Server) identityCall(ctx context.Context) (context.Context, context.CancelFunc, string) {
	given, _ := ctx.Value(credentialKey{}).(credential)
	ctx, cancel := context.WithTimeout(ctx, s.identityTimeout)
	return ctx, cancel, given.token
}

// GetFactors implements GET /v1/auth/factors.
func (s *Server) GetFactors(ctx context.Context, _ GetFactorsRequestObject) (GetFactorsResponseObject, error) {
	callCtx, cancel, token := s.identityCall(ctx)
	defer cancel()
	res, err := s.identity.GetFactors(callCtx, &identityv1.GetFactorsRequest{SessionToken: token})
	if err != nil {
		return nil, err
	}
	var body Factors
	body.Totp.Enabled = res.GetTotpEnabled()
	if at := res.GetTotpEnabledAt(); at != nil {
		enabledAt := at.AsTime()
		body.Totp.EnabledAt = &enabledAt
	}
	body.RecoveryCodes.Remaining = int(res.GetRecoveryCodesRemaining())
	body.Passkeys = make([]Passkey, 0, len(res.GetPasskeys()))
	for _, stored := range res.GetPasskeys() {
		passkey, err := passkeyBody(stored)
		if err != nil {
			return nil, err
		}
		body.Passkeys = append(body.Passkeys, passkey)
	}
	id := requestid.FromContext(ctx)
	return GetFactors200JSONResponse{Body: body, Headers: GetFactors200ResponseHeaders{XRequestID: &id}}, nil
}

// StartTotpEnrolment implements POST /v1/auth/factors/totp.
func (s *Server) StartTotpEnrolment(ctx context.Context, _ StartTotpEnrolmentRequestObject) (StartTotpEnrolmentResponseObject, error) {
	callCtx, cancel, token := s.identityCall(ctx)
	defer cancel()
	res, err := s.identity.StartTotpEnrolment(callCtx, &identityv1.StartTotpEnrolmentRequest{SessionToken: token})
	if err != nil {
		return nil, err
	}
	id := requestid.FromContext(ctx)
	return StartTotpEnrolment200JSONResponse{
		Body:    TotpEnrolment{Uri: res.GetUri(), Secret: res.GetSecret()},
		Headers: StartTotpEnrolment200ResponseHeaders{XRequestID: &id},
	}, nil
}

// ConfirmTotpEnrolment implements POST /v1/auth/factors/totp/confirm.
func (s *Server) ConfirmTotpEnrolment(ctx context.Context, request ConfirmTotpEnrolmentRequestObject) (ConfirmTotpEnrolmentResponseObject, error) {
	account, _ := ctx.Value(accountKey{}).(*identityv1.User)
	attempt, err := s.auth.allowTOTPConfirm(ctx, account.GetId())
	if err != nil {
		return nil, err
	}
	callCtx, cancel, token := s.identityCall(ctx)
	defer cancel()
	res, err := s.identity.ConfirmTotpEnrolment(callCtx, &identityv1.ConfirmTotpEnrolmentRequest{SessionToken: token, Code: request.Body.Code})
	attempt.done(ctx, err, userAttrs(account)...)
	if err != nil {
		return nil, err
	}
	id := requestid.FromContext(ctx)
	return ConfirmTotpEnrolment200JSONResponse{
		Body:    RecoveryCodes{RecoveryCodes: res.GetRecoveryCodes()},
		Headers: ConfirmTotpEnrolment200ResponseHeaders{XRequestID: &id},
	}, nil
}

// DisableTotp implements DELETE /v1/auth/factors/totp.
func (s *Server) DisableTotp(ctx context.Context, _ DisableTotpRequestObject) (DisableTotpResponseObject, error) {
	callCtx, cancel, token := s.identityCall(ctx)
	defer cancel()
	if _, err := s.identity.DisableTotp(callCtx, &identityv1.DisableTotpRequest{SessionToken: token}); err != nil {
		return nil, err
	}
	id := requestid.FromContext(ctx)
	return DisableTotp204Response{Headers: DisableTotp204ResponseHeaders{XRequestID: &id}}, nil
}

// RegenerateRecoveryCodes implements POST /v1/auth/factors/recovery-codes.
func (s *Server) RegenerateRecoveryCodes(ctx context.Context, _ RegenerateRecoveryCodesRequestObject) (RegenerateRecoveryCodesResponseObject, error) {
	callCtx, cancel, token := s.identityCall(ctx)
	defer cancel()
	res, err := s.identity.RegenerateRecoveryCodes(callCtx, &identityv1.RegenerateRecoveryCodesRequest{SessionToken: token})
	if err != nil {
		return nil, err
	}
	id := requestid.FromContext(ctx)
	return RegenerateRecoveryCodes200JSONResponse{
		Body:    RecoveryCodes{RecoveryCodes: res.GetRecoveryCodes()},
		Headers: RegenerateRecoveryCodes200ResponseHeaders{XRequestID: &id},
	}, nil
}
