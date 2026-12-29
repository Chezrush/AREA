package httpapi

import (
	"context"
	"encoding/json"
	"fmt"

	"google.golang.org/protobuf/types/known/timestamppb"

	identityv1 "github.com/Chezrush/AREA/server/gen/area/identity/v1"
	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

// operationPasskeyOptions has its own counters. A request that gets its options is given back: only
// the refused ones, such as those of a dead challenge, stay counted.
const operationPasskeyOptions = "passkey_options"

// BeginPasskeySecondStep implements POST /v1/auth/login/passkey-options. The login limits bound the
// refused requests of one challenge and of one address.
func (s *Server) BeginPasskeySecondStep(ctx context.Context, request BeginPasskeySecondStepRequestObject) (BeginPasskeySecondStepResponseObject, error) {
	attempt, err := s.auth.allow(ctx, operationPasskeyOptions, s.auth.Login, request.Body.Challenge)
	if err != nil {
		return nil, err
	}
	callCtx, cancel := context.WithTimeout(ctx, s.identityTimeout)
	defer cancel()
	res, err := s.identity.BeginPasskeySecondStep(callCtx, &identityv1.BeginPasskeySecondStepRequest{Challenge: request.Body.Challenge})
	attempt.done(ctx, err)
	if err != nil {
		return nil, err
	}
	body, err := passkeyOptions(res)
	if err != nil {
		return nil, err
	}
	id := requestid.FromContext(ctx)
	return BeginPasskeySecondStep200JSONResponse{Body: body, Headers: BeginPasskeySecondStep200ResponseHeaders{XRequestID: &id}}, nil
}

// BeginPasskeyReauthentication implements POST /v1/auth/reauthenticate/passkey-options.
func (s *Server) BeginPasskeyReauthentication(ctx context.Context, _ BeginPasskeyReauthenticationRequestObject) (BeginPasskeyReauthenticationResponseObject, error) {
	callCtx, cancel, token := s.identityCall(ctx)
	defer cancel()
	res, err := s.identity.BeginPasskeyReauthentication(callCtx, &identityv1.BeginPasskeyReauthenticationRequest{SessionToken: token})
	if err != nil {
		return nil, err
	}
	body, err := passkeyOptions(res)
	if err != nil {
		return nil, err
	}
	id := requestid.FromContext(ctx)
	return BeginPasskeyReauthentication200JSONResponse{Body: body, Headers: BeginPasskeyReauthentication200ResponseHeaders{XRequestID: &id}}, nil
}

// ceremonyMessage is the options of a ceremony, as identity returns them.
type ceremonyMessage interface {
	GetOptionsJson() []byte
	GetExpiresAt() *timestamppb.Timestamp
}

func passkeyOptions(res ceremonyMessage) (PasskeyOptions, error) {
	body := PasskeyOptions{ExpiresAt: res.GetExpiresAt().AsTime()}
	if err := json.Unmarshal(res.GetOptionsJson(), &body.PublicKey); err != nil {
		return PasskeyOptions{}, fmt.Errorf("decode passkey options: %w", err)
	}
	return body, nil
}
