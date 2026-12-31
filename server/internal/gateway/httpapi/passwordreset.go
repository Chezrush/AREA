package httpapi

import (
	"context"

	identityv1 "github.com/Chezrush/AREA/server/gen/area/identity/v1"
	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

// RequestPasswordReset implements POST /v1/auth/password-resets.
func (s *Server) RequestPasswordReset(ctx context.Context, request RequestPasswordResetRequestObject) (RequestPasswordResetResponseObject, error) {
	req := &identityv1.RequestPasswordResetRequest{Email: request.Body.Email, Locale: locale(request.Params.AcceptLanguage)}
	attempt, err := s.auth.allow(ctx, operationReset, s.auth.PasswordReset, req.GetEmail())
	if err != nil {
		return nil, err
	}
	callCtx, cancel := context.WithTimeout(ctx, s.identityTimeout)
	defer cancel()
	_, err = s.identity.RequestPasswordReset(callCtx, req)
	attempt.done(ctx, err)
	if err != nil {
		return nil, err
	}
	id := requestid.FromContext(ctx)
	return RequestPasswordReset202Response{Headers: RequestPasswordReset202ResponseHeaders{XRequestID: &id}}, nil
}

// ConfirmPasswordReset implements POST /v1/auth/password-resets/confirm.
func (s *Server) ConfirmPasswordReset(ctx context.Context, request ConfirmPasswordResetRequestObject) (ConfirmPasswordResetResponseObject, error) {
	attempt, err := s.auth.allowResetConfirm(ctx)
	if err != nil {
		return nil, err
	}
	callCtx, cancel := context.WithTimeout(ctx, s.identityTimeout)
	defer cancel()
	res, err := s.identity.ResetPassword(callCtx, &identityv1.ResetPasswordRequest{Token: request.Body.Token, Password: request.Body.Password})
	attempt.done(ctx, err, userAttrs(res.GetUser())...)
	if err != nil {
		return nil, err
	}
	s.auth.forgetFailedLogins(ctx, res.GetUser().GetEmail())
	id := requestid.FromContext(ctx)
	return ConfirmPasswordReset204Response{Headers: ConfirmPasswordReset204ResponseHeaders{XRequestID: &id}}, nil
}
