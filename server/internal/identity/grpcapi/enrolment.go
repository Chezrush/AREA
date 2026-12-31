package grpcapi

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/Chezrush/AREA/authkit/secondfactor/totp"

	identityv1 "github.com/Chezrush/AREA/server/gen/area/identity/v1"
	"github.com/Chezrush/AREA/server/internal/identity/app"
)

// StaffEnrolments is the use cases of the first sign-in of the staff served here.
type StaffEnrolments interface {
	StartStaffEnrolment(ctx context.Context, challenge, emailCode string) (totp.Enrolment, error)
	ConfirmStaffEnrolment(ctx context.Context, challenge, code string) (app.Session, []string, error)
}

// StartStaffEnrolment takes the e-mail code and gives a TOTP secret.
func (s *Server) StartStaffEnrolment(ctx context.Context, req *identityv1.StartStaffEnrolmentRequest) (*identityv1.StartStaffEnrolmentResponse, error) {
	enrolment, err := s.accounts.StartStaffEnrolment(ctx, req.GetChallenge(), req.GetCode())
	if err != nil {
		return nil, s.apiError(ctx, "start staff enrolment", err)
	}
	return &identityv1.StartStaffEnrolmentResponse{Uri: enrolment.URI, Secret: enrolment.Secret}, nil
}

// ConfirmStaffEnrolment enables TOTP and opens the session.
func (s *Server) ConfirmStaffEnrolment(ctx context.Context, req *identityv1.ConfirmStaffEnrolmentRequest) (*identityv1.ConfirmStaffEnrolmentResponse, error) {
	session, codes, err := s.accounts.ConfirmStaffEnrolment(ctx, req.GetChallenge(), req.GetCode())
	if err != nil {
		return nil, s.apiError(ctx, "confirm staff enrolment", err)
	}
	return &identityv1.ConfirmStaffEnrolmentResponse{
		User:          userMessage(session.User),
		SessionToken:  session.Token,
		ExpiresAt:     timestamppb.New(session.ExpiresAt),
		MaxExpiresAt:  timestamppb.New(session.MaxExpiresAt),
		RecoveryCodes: codes,
		BackOffice:    session.BackOffice,
	}, nil
}
