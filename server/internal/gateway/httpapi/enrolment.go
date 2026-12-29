package httpapi

import (
	"context"

	"google.golang.org/grpc"

	identityv1 "github.com/Chezrush/AREA/server/gen/area/identity/v1"
	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

// IdentityStaffEnrolments is the part of the identity service behind the first sign-in of the
// staff.
type IdentityStaffEnrolments interface {
	StartStaffEnrolment(ctx context.Context, in *identityv1.StartStaffEnrolmentRequest, opts ...grpc.CallOption) (*identityv1.StartStaffEnrolmentResponse, error)
	ConfirmStaffEnrolment(ctx context.Context, in *identityv1.ConfirmStaffEnrolmentRequest, opts ...grpc.CallOption) (*identityv1.ConfirmStaffEnrolmentResponse, error)
}

// StartStaffEnrolment implements POST /v1/auth/login/enrolment/totp. identity bounds the codes
// tried on an account; here the failures of an address are bounded.
func (s *Server) StartStaffEnrolment(ctx context.Context, request StartStaffEnrolmentRequestObject) (StartStaffEnrolmentResponseObject, error) {
	attempt, err := s.auth.allowEnrolment(ctx)
	if err != nil {
		return nil, err
	}
	callCtx, cancel := context.WithTimeout(ctx, s.identityTimeout)
	defer cancel()
	res, err := s.identity.StartStaffEnrolment(callCtx, &identityv1.StartStaffEnrolmentRequest{
		Challenge: request.Body.Challenge, Code: request.Body.Code,
	})
	attempt.done(ctx, err)
	if err != nil {
		return nil, err
	}
	id := requestid.FromContext(ctx)
	return StartStaffEnrolment200JSONResponse{
		Body:    TotpEnrolment{Uri: res.GetUri(), Secret: res.GetSecret()},
		Headers: StartStaffEnrolment200ResponseHeaders{XRequestID: &id},
	}, nil
}

// ConfirmStaffEnrolment implements POST /v1/auth/login/enrolment/totp/confirm.
func (s *Server) ConfirmStaffEnrolment(ctx context.Context, request ConfirmStaffEnrolmentRequestObject) (ConfirmStaffEnrolmentResponseObject, error) {
	attempt, err := s.auth.allowEnrolment(ctx)
	if err != nil {
		return nil, err
	}
	callCtx, cancel := context.WithTimeout(ctx, s.identityTimeout)
	defer cancel()
	res, err := s.identity.ConfirmStaffEnrolment(callCtx, &identityv1.ConfirmStaffEnrolmentRequest{
		Challenge: request.Body.Challenge, Code: request.Body.Code,
	})
	attempt.done(ctx, err, userAttrs(res.GetUser())...)
	if err != nil {
		return nil, err
	}
	session, cookie, err := openedSession(res, request.Body.Session == ConfirmStaffEnrolmentJSONBodySessionBearer)
	if err != nil {
		return nil, err
	}
	id := requestid.FromContext(ctx)
	return ConfirmStaffEnrolment200JSONResponse{
		Body: StaffEnrolmentSession{
			User: session.User, ExpiresAt: session.ExpiresAt, Token: session.Token, RecoveryCodes: res.GetRecoveryCodes(),
		},
		Headers: ConfirmStaffEnrolment200ResponseHeaders{XRequestID: &id, SetCookie: cookie},
	}, nil
}
