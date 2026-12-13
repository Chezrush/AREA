// Package grpcapi serves area.identity.v1.IdentityService.
package grpcapi

import (
	"context"
	"errors"
	"log/slog"

	"google.golang.org/protobuf/types/known/timestamppb"

	identityv1 "github.com/Chezrush/AREA/server/gen/area/identity/v1"
	"github.com/Chezrush/AREA/server/internal/identity/app"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

const errorDomain = "area.identity"

// Accounts is the use cases served here.
type Accounts interface {
	Register(ctx context.Context, r app.Registration) (app.User, error)
	ConfirmEmail(ctx context.Context, token string) error
}

// Server implements IdentityService. The session methods answer Unimplemented.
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
	return &identityv1.RegisterResponse{User: &identityv1.User{
		Id:             user.ID.String(),
		Email:          user.Email,
		EmailConfirmed: user.Confirmed,
		CreatedAt:      timestamppb.New(user.CreatedAt),
	}}, nil
}

// ConfirmEmail confirms an account.
func (s *Server) ConfirmEmail(ctx context.Context, req *identityv1.ConfirmEmailRequest) (*identityv1.ConfirmEmailResponse, error) {
	if err := s.accounts.ConfirmEmail(ctx, req.GetToken()); err != nil {
		return nil, s.apiError(ctx, "confirm email", err)
	}
	return &identityv1.ConfirmEmailResponse{}, nil
}

// apiError maps err to the gRPC error of this service. An unexpected error is
// logged here, since its cause does not leave the service.
func (s *Server) apiError(ctx context.Context, operation string, err error) error {
	var known *apperr.Error
	if !errors.As(err, &known) {
		s.logger.ErrorContext(ctx, operation+" failed", slog.Any("error", err))
	}
	return apperr.ToGRPC(errorDomain, err)
}
