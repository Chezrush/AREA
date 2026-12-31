package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"uuid"

	openapitypes "github.com/oapi-codegen/runtime/types"
	"google.golang.org/grpc"

	identityv1 "github.com/Chezrush/AREA/server/gen/area/identity/v1"
	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

// IdentityPasskeys is the part of the identity service about the passkeys.
type IdentityPasskeys interface {
	BeginPasskeyRegistration(ctx context.Context, in *identityv1.BeginPasskeyRegistrationRequest, opts ...grpc.CallOption) (*identityv1.BeginPasskeyRegistrationResponse, error)
	RegisterPasskey(ctx context.Context, in *identityv1.RegisterPasskeyRequest, opts ...grpc.CallOption) (*identityv1.RegisterPasskeyResponse, error)
	RenamePasskey(ctx context.Context, in *identityv1.RenamePasskeyRequest, opts ...grpc.CallOption) (*identityv1.RenamePasskeyResponse, error)
	DeletePasskey(ctx context.Context, in *identityv1.DeletePasskeyRequest, opts ...grpc.CallOption) (*identityv1.DeletePasskeyResponse, error)
	BeginPasskeySecondStep(ctx context.Context, in *identityv1.BeginPasskeySecondStepRequest, opts ...grpc.CallOption) (*identityv1.BeginPasskeySecondStepResponse, error)
	BeginPasskeyReauthentication(ctx context.Context, in *identityv1.BeginPasskeyReauthenticationRequest, opts ...grpc.CallOption) (*identityv1.BeginPasskeyReauthenticationResponse, error)
}

// BeginPasskeyRegistration implements POST /v1/auth/factors/passkeys/options.
func (s *Server) BeginPasskeyRegistration(ctx context.Context, _ BeginPasskeyRegistrationRequestObject) (BeginPasskeyRegistrationResponseObject, error) {
	callCtx, cancel, token := s.identityCall(ctx)
	defer cancel()
	res, err := s.identity.BeginPasskeyRegistration(callCtx, &identityv1.BeginPasskeyRegistrationRequest{SessionToken: token})
	if err != nil {
		return nil, err
	}
	body, err := passkeyOptions(res)
	if err != nil {
		return nil, err
	}
	id := requestid.FromContext(ctx)
	return BeginPasskeyRegistration200JSONResponse{Body: body, Headers: BeginPasskeyRegistration200ResponseHeaders{XRequestID: &id}}, nil
}

// RegisterPasskey implements POST /v1/auth/factors/passkeys.
func (s *Server) RegisterPasskey(ctx context.Context, request RegisterPasskeyRequestObject) (RegisterPasskeyResponseObject, error) {
	credential, err := json.Marshal(request.Body.Credential)
	if err != nil {
		return nil, fmt.Errorf("encode passkey credential: %w", err)
	}
	callCtx, cancel, token := s.identityCall(ctx)
	defer cancel()
	res, err := s.identity.RegisterPasskey(callCtx, &identityv1.RegisterPasskeyRequest{SessionToken: token, Name: request.Body.Name, CredentialJson: credential})
	if err != nil {
		return nil, err
	}
	stored, err := passkeyBody(res.GetPasskey())
	if err != nil {
		return nil, err
	}
	body := RegisteredPasskey{Passkey: stored}
	if codes := res.GetRecoveryCodes(); len(codes) > 0 {
		body.RecoveryCodes = &codes
	}
	id := requestid.FromContext(ctx)
	return RegisterPasskey201JSONResponse{Body: body, Headers: RegisterPasskey201ResponseHeaders{XRequestID: &id}}, nil
}

// RenamePasskey implements PATCH /v1/auth/factors/passkeys/{passkeyId}.
func (s *Server) RenamePasskey(ctx context.Context, request RenamePasskeyRequestObject) (RenamePasskeyResponseObject, error) {
	callCtx, cancel, token := s.identityCall(ctx)
	defer cancel()
	req := &identityv1.RenamePasskeyRequest{SessionToken: token, PasskeyId: uuid.UUID(request.PasskeyId).String(), Name: request.Body.Name}
	if _, err := s.identity.RenamePasskey(callCtx, req); err != nil {
		return nil, err
	}
	id := requestid.FromContext(ctx)
	return RenamePasskey204Response{Headers: RenamePasskey204ResponseHeaders{XRequestID: &id}}, nil
}

// DeletePasskey implements DELETE /v1/auth/factors/passkeys/{passkeyId}.
func (s *Server) DeletePasskey(ctx context.Context, request DeletePasskeyRequestObject) (DeletePasskeyResponseObject, error) {
	callCtx, cancel, token := s.identityCall(ctx)
	defer cancel()
	req := &identityv1.DeletePasskeyRequest{SessionToken: token, PasskeyId: uuid.UUID(request.PasskeyId).String()}
	if _, err := s.identity.DeletePasskey(callCtx, req); err != nil {
		return nil, err
	}
	id := requestid.FromContext(ctx)
	return DeletePasskey204Response{Headers: DeletePasskey204ResponseHeaders{XRequestID: &id}}, nil
}

// passkeyBody is a passkey as the API shows it.
func passkeyBody(stored *identityv1.Passkey) (Passkey, error) {
	passkeyID, err := uuid.Parse(stored.GetId())
	if err != nil {
		return Passkey{}, fmt.Errorf("identity gave a passkey without a valid id: %w", err)
	}
	body := Passkey{Id: openapitypes.UUID(passkeyID), Name: stored.GetName(), CreatedAt: stored.GetCreatedAt().AsTime(), Synced: stored.GetSynced()}
	if at := stored.GetLastUsedAt(); at != nil {
		lastUsedAt := at.AsTime()
		body.LastUsedAt = &lastUsedAt
	}
	return body, nil
}
