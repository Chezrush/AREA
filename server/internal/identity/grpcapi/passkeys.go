package grpcapi

import (
	"context"
	"uuid"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/Chezrush/AREA/authkit/secondfactor/passkey"

	identityv1 "github.com/Chezrush/AREA/server/gen/area/identity/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// Passkeys is the use cases of the passkeys served here.
type Passkeys interface {
	BeginPasskeyRegistration(ctx context.Context, token string) (passkey.Ceremony, error)
	RegisterPasskey(ctx context.Context, token, name string, response []byte) (passkey.Registered, error)
	RenamePasskey(ctx context.Context, token string, passkeyID uuid.UUID, name string) error
	DeletePasskey(ctx context.Context, token string, passkeyID uuid.UUID) error
}

// BeginPasskeyRegistration returns the options of the authenticator.
func (s *Server) BeginPasskeyRegistration(ctx context.Context, req *identityv1.BeginPasskeyRegistrationRequest) (*identityv1.BeginPasskeyRegistrationResponse, error) {
	ceremony, err := s.accounts.BeginPasskeyRegistration(ctx, req.GetSessionToken())
	if err != nil {
		return nil, s.apiError(ctx, "begin passkey registration", err)
	}
	return &identityv1.BeginPasskeyRegistrationResponse{OptionsJson: ceremony.Options, ExpiresAt: timestamppb.New(ceremony.ExpiresAt)}, nil
}

// RegisterPasskey stores the passkey of an authenticator.
func (s *Server) RegisterPasskey(ctx context.Context, req *identityv1.RegisterPasskeyRequest) (*identityv1.RegisterPasskeyResponse, error) {
	registered, err := s.accounts.RegisterPasskey(ctx, req.GetSessionToken(), req.GetName(), req.GetCredentialJson())
	if err != nil {
		return nil, s.apiError(ctx, "register passkey", err)
	}
	return &identityv1.RegisterPasskeyResponse{Passkey: passkeyMessage(registered.Passkey), RecoveryCodes: registered.RecoveryCodes}, nil
}

// RenamePasskey renames a passkey.
func (s *Server) RenamePasskey(ctx context.Context, req *identityv1.RenamePasskeyRequest) (*identityv1.RenamePasskeyResponse, error) {
	id, err := passkeyID(req.GetPasskeyId())
	if err == nil {
		err = s.accounts.RenamePasskey(ctx, req.GetSessionToken(), id, req.GetName())
	}
	if err != nil {
		return nil, s.apiError(ctx, "rename passkey", err)
	}
	return &identityv1.RenamePasskeyResponse{}, nil
}

// DeletePasskey removes a passkey.
func (s *Server) DeletePasskey(ctx context.Context, req *identityv1.DeletePasskeyRequest) (*identityv1.DeletePasskeyResponse, error) {
	id, err := passkeyID(req.GetPasskeyId())
	if err == nil {
		err = s.accounts.DeletePasskey(ctx, req.GetSessionToken(), id)
	}
	if err != nil {
		return nil, s.apiError(ctx, "delete passkey", err)
	}
	return &identityv1.DeletePasskeyResponse{}, nil
}

// passkeyID reads an identifier: one that is not a UUID names no passkey.
func passkeyID(value string) (uuid.UUID, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return uuid.Nil(), apperr.New(apperr.AuthPasskeyNotFound, "No such passkey.")
	}
	return id, nil
}

func passkeyMessage(stored passkey.Passkey) *identityv1.Passkey {
	message := &identityv1.Passkey{Id: stored.ID.String(), Name: stored.Name, CreatedAt: timestamppb.New(stored.CreatedAt), Synced: stored.Synced}
	if !stored.LastUsedAt.IsZero() {
		message.LastUsedAt = timestamppb.New(stored.LastUsedAt)
	}
	return message
}
