package httpapi

import (
	"context"
	"fmt"
	"log/slog"
	"unicode/utf8"
	"uuid"

	openapitypes "github.com/oapi-codegen/runtime/types"
	"golang.org/x/text/language"
	"google.golang.org/grpc"

	identityv1 "github.com/Chezrush/AREA/server/gen/area/identity/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/lang"
	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

// Identity is the part of the identity service that the gateway calls.
type Identity interface {
	Register(ctx context.Context, in *identityv1.RegisterRequest, opts ...grpc.CallOption) (*identityv1.RegisterResponse, error)
	ConfirmEmail(ctx context.Context, in *identityv1.ConfirmEmailRequest, opts ...grpc.CallOption) (*identityv1.ConfirmEmailResponse, error)
	RequestPasswordReset(ctx context.Context, in *identityv1.RequestPasswordResetRequest, opts ...grpc.CallOption) (*identityv1.RequestPasswordResetResponse, error)
	ResetPassword(ctx context.Context, in *identityv1.ResetPasswordRequest, opts ...grpc.CallOption) (*identityv1.ResetPasswordResponse, error)
	Login(ctx context.Context, in *identityv1.LoginRequest, opts ...grpc.CallOption) (*identityv1.LoginResponse, error)
	ValidateSession(ctx context.Context, in *identityv1.ValidateSessionRequest, opts ...grpc.CallOption) (*identityv1.ValidateSessionResponse, error)
	CompleteSecondStep(ctx context.Context, in *identityv1.CompleteSecondStepRequest, opts ...grpc.CallOption) (*identityv1.CompleteSecondStepResponse, error)
	Logout(ctx context.Context, in *identityv1.LogoutRequest, opts ...grpc.CallOption) (*identityv1.LogoutResponse, error)
	Reauthenticate(ctx context.Context, in *identityv1.ReauthenticateRequest, opts ...grpc.CallOption) (*identityv1.ReauthenticateResponse, error)
	IdentityFactors
	IdentityStaffEnrolments
}

// The languages of the emails. The first one is the default.
var locales = supportedTags()

func supportedTags() []language.Tag {
	codes := lang.Supported()
	tags := make([]language.Tag, 0, len(codes))
	for _, code := range codes {
		tags = append(tags, language.Make(code))
	}
	return tags
}

var localeMatcher = language.NewMatcher(locales)

// locale picks the language of an email from an Accept-Language header.
func locale(header *string) string {
	if header == nil {
		return locales[0].String()
	}
	// A header that cannot be parsed gives no tag, hence the default.
	tags, _, _ := language.ParseAcceptLanguage(*header)
	_, index, _ := localeMatcher.Match(tags...)
	return locales[index].String()
}

// Register implements POST /v1/auth/register.
func (s *Server) Register(ctx context.Context, request RegisterRequestObject) (RegisterResponseObject, error) {
	req := &identityv1.RegisterRequest{
		Email:    request.Body.Email,
		Password: request.Body.Password,
		Locale:   locale(request.Params.AcceptLanguage),
	}
	if key := request.Params.IdempotencyKey; key != nil {
		// A header may hold any byte, a protobuf string only UTF-8.
		if !utf8.ValidString(*key) {
			return nil, apperr.New(apperr.RequestInvalid, "The Idempotency-Key header is not UTF-8.")
		}
		req.IdempotencyKey = *key
	}
	attempt, err := s.auth.allow(ctx, operationRegister, s.auth.Register, req.GetEmail())
	if err != nil {
		return nil, err
	}
	callCtx, cancel := context.WithTimeout(ctx, s.identityTimeout)
	defer cancel()
	res, err := s.identity.Register(callCtx, req)
	attempt.done(ctx, err, userAttrs(res.GetUser())...)
	if err != nil {
		return nil, err
	}
	user, err := userBody(res.GetUser())
	if err != nil {
		return nil, err
	}
	id := requestid.FromContext(ctx)
	return Register201JSONResponse{Body: user, Headers: Register201ResponseHeaders{XRequestID: &id}}, nil
}

// ConfirmEmail implements POST /v1/auth/confirm.
func (s *Server) ConfirmEmail(ctx context.Context, request ConfirmEmailRequestObject) (ConfirmEmailResponseObject, error) {
	// The token stands for the account: it bounds the passwords tried on one link.
	attempt, err := s.auth.allow(ctx, operationConfirm, s.auth.Confirm, request.Body.Token)
	if err != nil {
		return nil, err
	}
	callCtx, cancel := context.WithTimeout(ctx, s.identityTimeout)
	defer cancel()
	_, err = s.identity.ConfirmEmail(callCtx, &identityv1.ConfirmEmailRequest{Token: request.Body.Token, Password: request.Body.Password})
	attempt.done(ctx, err)
	if err != nil {
		return nil, err
	}
	id := requestid.FromContext(ctx)
	return ConfirmEmail204Response{Headers: ConfirmEmail204ResponseHeaders{XRequestID: &id}}, nil
}

// userAttrs names the account of a successful attempt in its log line.
func userAttrs(u *identityv1.User) []slog.Attr {
	if u.GetId() == "" {
		return nil
	}
	return []slog.Attr{slog.String("user_id", u.GetId())}
}

func userBody(u *identityv1.User) (User, error) {
	id, err := uuid.Parse(u.GetId())
	if err != nil {
		return User{}, fmt.Errorf("identity sent a user without a UUID: %w", err)
	}
	return User{
		Id:             openapitypes.UUID(id),
		Email:          u.GetEmail(),
		EmailConfirmed: u.GetEmailConfirmed(),
		CreatedAt:      u.GetCreatedAt().AsTime(),
	}, nil
}
