// Package grpcapi serves area.identity.v1.IdentityService.
package grpcapi

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/Chezrush/AREA/authkit/secondfactor"

	identityv1 "github.com/Chezrush/AREA/server/gen/area/identity/v1"
	"github.com/Chezrush/AREA/server/internal/identity/app"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

const errorDomain = "area.identity"

// Accounts is the use cases served here.
type Accounts interface {
	Register(ctx context.Context, r app.Registration) (app.User, error)
	ConfirmEmail(ctx context.Context, token, password string) error
	RequestPasswordReset(ctx context.Context, email, locale string) error
	ResetPassword(ctx context.Context, token, password string) (app.User, error)
	Login(ctx context.Context, email, password string, backOffice bool) (app.Session, error)
	CompleteSecondStep(ctx context.Context, challenge, method string, proof secondfactor.Proof) (app.Session, error)
	ValidateSession(ctx context.Context, token string) (app.Session, error)
	Logout(ctx context.Context, token string) error
	Reauthenticate(ctx context.Context, token, password string) (time.Time, error)
	Factors
	Passkeys
	StaffEnrolments
}

// Server implements IdentityService.
type Server struct {
	identityv1.UnimplementedIdentityServiceServer
	accounts Accounts
	logger   *slog.Logger
}

// New returns the identity gRPC server.
func New(accounts Accounts, logger *slog.Logger) *Server {
	return &Server{accounts: accounts, logger: logger}
}

// Register creates an account.
func (s *Server) Register(ctx context.Context, req *identityv1.RegisterRequest) (*identityv1.RegisterResponse, error) {
	user, err := s.accounts.Register(ctx, app.Registration{
		Email:          req.GetEmail(),
		Password:       req.GetPassword(),
		IdempotencyKey: req.GetIdempotencyKey(),
		Locale:         req.GetLocale(),
	})
	if err != nil {
		return nil, s.apiError(ctx, "register", err)
	}
	return &identityv1.RegisterResponse{User: userMessage(user)}, nil
}

// ConfirmEmail confirms an account.
func (s *Server) ConfirmEmail(ctx context.Context, req *identityv1.ConfirmEmailRequest) (*identityv1.ConfirmEmailResponse, error) {
	if err := s.accounts.ConfirmEmail(ctx, req.GetToken(), req.GetPassword()); err != nil {
		return nil, s.apiError(ctx, "confirm email", err)
	}
	return &identityv1.ConfirmEmailResponse{}, nil
}

// RequestPasswordReset sends a reset link.
func (s *Server) RequestPasswordReset(ctx context.Context, req *identityv1.RequestPasswordResetRequest) (*identityv1.RequestPasswordResetResponse, error) {
	if err := s.accounts.RequestPasswordReset(ctx, req.GetEmail(), req.GetLocale()); err != nil {
		return nil, s.apiError(ctx, "request password reset", err)
	}
	return &identityv1.RequestPasswordResetResponse{}, nil
}

// ResetPassword replaces a forgotten password.
func (s *Server) ResetPassword(ctx context.Context, req *identityv1.ResetPasswordRequest) (*identityv1.ResetPasswordResponse, error) {
	user, err := s.accounts.ResetPassword(ctx, req.GetToken(), req.GetPassword())
	if err != nil {
		return nil, s.apiError(ctx, "reset password", err)
	}
	return &identityv1.ResetPasswordResponse{User: userMessage(user)}, nil
}

// Login opens a session.
func (s *Server) Login(ctx context.Context, req *identityv1.LoginRequest) (*identityv1.LoginResponse, error) {
	session, err := s.accounts.Login(ctx, req.GetEmail(), req.GetPassword(), req.GetBackOffice())
	if err != nil {
		return nil, s.apiError(ctx, "login", err)
	}
	if second := session.SecondStep; second != nil {
		return &identityv1.LoginResponse{User: userMessage(session.User), SecondStep: &identityv1.SecondStepChallenge{
			Challenge: second.Token, Methods: second.Methods, ExpiresAt: timestamppb.New(second.ExpiresAt),
			EnrolmentRequired: session.EnrolmentRequired,
		}}, nil
	}
	return &identityv1.LoginResponse{
		User:         userMessage(session.User),
		SessionToken: session.Token,
		ExpiresAt:    timestamppb.New(session.ExpiresAt),
		MaxExpiresAt: timestamppb.New(session.MaxExpiresAt),
	}, nil
}

// CompleteSecondStep opens the session of a login challenge.
func (s *Server) CompleteSecondStep(ctx context.Context, req *identityv1.CompleteSecondStepRequest) (*identityv1.CompleteSecondStepResponse, error) {
	proof := secondfactor.Proof{Code: req.GetCode(), Assertion: req.GetPasskeyAssertionJson()}
	session, err := s.accounts.CompleteSecondStep(ctx, req.GetChallenge(), req.GetMethod(), proof)
	if err != nil {
		return nil, s.apiError(ctx, "complete second step", err)
	}
	return &identityv1.CompleteSecondStepResponse{
		User:         userMessage(session.User),
		SessionToken: session.Token,
		ExpiresAt:    timestamppb.New(session.ExpiresAt),
		MaxExpiresAt: timestamppb.New(session.MaxExpiresAt),
		BackOffice:   session.BackOffice,
	}, nil
}

// ValidateSession returns the user of a session.
func (s *Server) ValidateSession(ctx context.Context, req *identityv1.ValidateSessionRequest) (*identityv1.ValidateSessionResponse, error) {
	session, err := s.accounts.ValidateSession(ctx, req.GetSessionToken())
	if err != nil {
		return nil, s.apiError(ctx, "validate session", err)
	}
	res := &identityv1.ValidateSessionResponse{
		User:           userMessage(session.User),
		ExpiresAt:      timestamppb.New(session.ExpiresAt),
		AssuranceLevel: int32(session.Level), //nolint:gosec // 1 or 2
		BackOffice:     session.BackOffice,
	}
	for _, role := range session.Roles {
		res.PlatformRoles = append(res.PlatformRoles, string(role))
	}
	if !session.SecondFactorAt.IsZero() {
		res.SecondFactorAt = timestamppb.New(session.SecondFactorAt)
	}
	return res, nil
}

// Logout closes a session.
func (s *Server) Logout(ctx context.Context, req *identityv1.LogoutRequest) (*identityv1.LogoutResponse, error) {
	if err := s.accounts.Logout(ctx, req.GetSessionToken()); err != nil {
		return nil, s.apiError(ctx, "logout", err)
	}
	return &identityv1.LogoutResponse{}, nil
}

// Reauthenticate checks a new proof of identity for a session.
func (s *Server) Reauthenticate(ctx context.Context, req *identityv1.ReauthenticateRequest) (*identityv1.ReauthenticateResponse, error) {
	// An unset proof reads as an empty password, which is refused as a missing one.
	var until time.Time
	var err error
	if proof, ok := req.GetProof().(*identityv1.ReauthenticateRequest_PasskeyAssertionJson); ok {
		until, err = s.accounts.ReauthenticateWithPasskey(ctx, req.GetSessionToken(), proof.PasskeyAssertionJson)
	} else {
		until, err = s.accounts.Reauthenticate(ctx, req.GetSessionToken(), req.GetPassword())
	}
	if err != nil {
		return nil, s.apiError(ctx, "reauthenticate", err)
	}
	return &identityv1.ReauthenticateResponse{ReauthenticatedUntil: timestamppb.New(until)}, nil
}

func userMessage(user app.User) *identityv1.User {
	return &identityv1.User{
		Id:             user.ID.String(),
		Email:          user.Email,
		EmailConfirmed: user.Confirmed,
		CreatedAt:      timestamppb.New(user.CreatedAt),
	}
}

// apiError maps err to the gRPC error of this service. An unexpected error is
// logged here, since its cause does not leave the service.
func (s *Server) apiError(ctx context.Context, operation string, err error) error {
	if _, ok := errors.AsType[*apperr.Error](err); !ok {
		s.logger.ErrorContext(ctx, "call failed", slog.String("operation", operation), slog.Any("error", err))
	}
	return apperr.ToGRPC(errorDomain, err)
}
