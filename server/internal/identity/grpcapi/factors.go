package grpcapi

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/Chezrush/AREA/authkit/secondfactor/totp"

	identityv1 "github.com/Chezrush/AREA/server/gen/area/identity/v1"
	"github.com/Chezrush/AREA/server/internal/identity/app"
)

// Factors is the use cases of the second factor served here.
type Factors interface {
	Factors(ctx context.Context, token string) (app.Factors, error)
	StartTOTPEnrolment(ctx context.Context, token string) (totp.Enrolment, error)
	ConfirmTOTPEnrolment(ctx context.Context, token, code string) ([]string, error)
	DisableTOTP(ctx context.Context, token string) error
	RegenerateRecoveryCodes(ctx context.Context, token string) ([]string, error)
}

// GetFactors returns the second factors of the user of a session.
func (s *Server) GetFactors(ctx context.Context, req *identityv1.GetFactorsRequest) (*identityv1.GetFactorsResponse, error) {
	factors, err := s.accounts.Factors(ctx, req.GetSessionToken())
	if err != nil {
		return nil, s.apiError(ctx, "get factors", err)
	}
	res := &identityv1.GetFactorsResponse{
		TotpEnabled:            factors.TOTP.Enabled,
		RecoveryCodesRemaining: int32(factors.RecoveryCodes), //nolint:gosec // at most one set of codes
		SecondStepEnabled:      factors.SecondStep,
	}
	for _, stored := range factors.Passkeys {
		res.Passkeys = append(res.Passkeys, passkeyMessage(stored))
	}
	if factors.TOTP.Enabled {
		res.TotpEnabledAt = timestamppb.New(factors.TOTP.Since)
	}
	return res, nil
}

// StartTotpEnrolment gives a new TOTP secret.
func (s *Server) StartTotpEnrolment(ctx context.Context, req *identityv1.StartTotpEnrolmentRequest) (*identityv1.StartTotpEnrolmentResponse, error) {
	enrolment, err := s.accounts.StartTOTPEnrolment(ctx, req.GetSessionToken())
	if err != nil {
		return nil, s.apiError(ctx, "start totp enrolment", err)
	}
	return &identityv1.StartTotpEnrolmentResponse{Uri: enrolment.URI, Secret: enrolment.Secret}, nil
}

// ConfirmTotpEnrolment enables TOTP.
func (s *Server) ConfirmTotpEnrolment(ctx context.Context, req *identityv1.ConfirmTotpEnrolmentRequest) (*identityv1.ConfirmTotpEnrolmentResponse, error) {
	codes, err := s.accounts.ConfirmTOTPEnrolment(ctx, req.GetSessionToken(), req.GetCode())
	if err != nil {
		return nil, s.apiError(ctx, "confirm totp enrolment", err)
	}
	return &identityv1.ConfirmTotpEnrolmentResponse{RecoveryCodes: codes}, nil
}

// DisableTotp removes TOTP.
func (s *Server) DisableTotp(ctx context.Context, req *identityv1.DisableTotpRequest) (*identityv1.DisableTotpResponse, error) {
	if err := s.accounts.DisableTOTP(ctx, req.GetSessionToken()); err != nil {
		return nil, s.apiError(ctx, "disable totp", err)
	}
	return &identityv1.DisableTotpResponse{}, nil
}

// RegenerateRecoveryCodes replaces the recovery codes.
func (s *Server) RegenerateRecoveryCodes(ctx context.Context, req *identityv1.RegenerateRecoveryCodesRequest) (*identityv1.RegenerateRecoveryCodesResponse, error) {
	codes, err := s.accounts.RegenerateRecoveryCodes(ctx, req.GetSessionToken())
	if err != nil {
		return nil, s.apiError(ctx, "regenerate recovery codes", err)
	}
	return &identityv1.RegenerateRecoveryCodesResponse{RecoveryCodes: codes}, nil
}
