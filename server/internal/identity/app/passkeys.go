package app

import (
	"context"
	"errors"
	"uuid"

	"github.com/Chezrush/AREA/authkit/secondfactor/passkey"

	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// BeginPasskeyRegistration returns what the authenticator needs to make a passkey. It asks for a
// recent authentication.
func (a *Accounts) BeginPasskeyRegistration(ctx context.Context, token string) (passkey.Ceremony, error) {
	user, err := a.RequireRecentAuth(ctx, token)
	if err != nil {
		return passkey.Ceremony{}, err
	}
	ceremony, err := a.passkeys.BeginRegistration(ctx, user, token)
	return ceremony, passkeyError(err)
}

// RegisterPasskey checks the answer of the authenticator and stores the passkey under name. It asks
// for a recent authentication: whoever holds a stolen session must not add their own key.
func (a *Accounts) RegisterPasskey(ctx context.Context, token, name string, response []byte) (passkey.Registered, error) {
	user, err := a.RequireRecentAuth(ctx, token)
	if err != nil {
		return passkey.Registered{}, err
	}
	registered, err := a.passkeys.FinishRegistration(ctx, user.ID, token, name, response)
	return registered, passkeyError(err)
}

// RenamePasskey renames a passkey of the user of a session.
func (a *Accounts) RenamePasskey(ctx context.Context, token string, passkeyID uuid.UUID, name string) error {
	live, err := a.sessions.Validate(ctx, token)
	if err != nil {
		return apiError(err)
	}
	return passkeyError(a.passkeys.Rename(ctx, live.User.ID, passkeyID, name))
}

// DeletePasskey removes a passkey, and the recovery codes when it was the last factor. It asks for
// a recent authentication.
func (a *Accounts) DeletePasskey(ctx context.Context, token string, passkeyID uuid.UUID) error {
	user, err := a.RequireRecentAuth(ctx, token)
	if err != nil {
		return err
	}
	return passkeyError(a.passkeys.Delete(ctx, user.ID, passkeyID))
}

// passkeyError is apiError for the refusals of the passkeys.
func passkeyError(err error) error {
	switch {
	case errors.Is(err, passkey.ErrNoCeremony):
		return apperr.New(apperr.AuthEnrolmentNotStarted, "There is no registration to finish: start one.")
	case errors.Is(err, passkey.ErrRejected):
		return apperr.New(apperr.AuthPasskeyRejected, "The passkey was not accepted.")
	case errors.Is(err, passkey.ErrAlreadyRegistered):
		return apperr.New(apperr.AuthPasskeyAlreadyRegistered, "This passkey is already registered.")
	case errors.Is(err, passkey.ErrNotFound):
		return apperr.New(apperr.AuthPasskeyNotFound, "No such passkey.")
	case errors.Is(err, passkey.ErrStaffNeedsTOTP):
		return apperr.New(apperr.AuthFactorRequired, "A staff member enables an authenticator application first.")
	case errors.Is(err, passkey.ErrName):
		return apperr.Invalid(apperr.Field{Pointer: "/name", Code: apperr.ValidationInvalid, Message: "The name is empty, too long or has control characters."})
	default:
		return apiError(err)
	}
}
