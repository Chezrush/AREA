package app

import (
	"context"
	"errors"
	"time"

	"github.com/Chezrush/AREA/authkit/secondfactor"
	"github.com/Chezrush/AREA/authkit/secondfactor/passkey"
	"github.com/Chezrush/AREA/authkit/session"

	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// BeginPasskeySecondStep returns what the authenticator needs to answer a login challenge with a
// passkey of its account. It does not count as an attempt: CompleteSecondStep does.
func (a *Accounts) BeginPasskeySecondStep(ctx context.Context, challenge string) (passkey.Ceremony, error) {
	user, err := a.second.Pending(ctx, challenge)
	if err != nil {
		return passkey.Ceremony{}, apiError(err)
	}
	ceremony, err := a.passkeys.BeginSecondStep(ctx, user.ID, challenge)
	// As at the second step itself, for a method that the account does not have.
	if errors.Is(err, passkey.ErrNoPasskey) || errors.Is(err, passkey.ErrStaffNeedsTOTP) {
		return passkey.Ceremony{}, apperr.New(apperr.AuthInvalidSecondStep, "The account cannot use a passkey here.")
	}
	return ceremony, passkeyError(err)
}

// BeginPasskeyReauthentication returns what the authenticator needs to prove again who the user of
// a session is.
func (a *Accounts) BeginPasskeyReauthentication(ctx context.Context, token string) (passkey.Ceremony, error) {
	live, err := a.sessions.Validate(ctx, token)
	if err != nil {
		return passkey.Ceremony{}, apiError(err)
	}
	ceremony, err := a.passkeys.BeginReauthentication(ctx, live.User.ID, token)
	if errors.Is(err, passkey.ErrNoPasskey) {
		return passkey.Ceremony{}, apperr.New(apperr.AuthFactorNotEnabled, "No passkey is registered here.")
	}
	return ceremony, passkeyError(err)
}

// ReauthenticateWithPasskey is Reauthenticate with the answer to BeginPasskeyReauthentication.
func (a *Accounts) ReauthenticateWithPasskey(ctx context.Context, token string, assertion []byte) (time.Time, error) {
	if err := requireProof(session.Passkey, secondfactor.Proof{Assertion: assertion}); err != nil {
		return time.Time{}, err
	}
	until, err := a.reauth.Reauthenticate(ctx, token, a.passkeys.Reauthentication(token, assertion))
	if errors.Is(err, passkey.ErrRejected) || errors.Is(err, passkey.ErrNoCeremony) || errors.Is(err, passkey.ErrStaffNeedsTOTP) {
		return time.Time{}, passkeyRefused()
	}
	if err != nil {
		return time.Time{}, apiError(err)
	}
	return until, nil
}

// requireProof names the field that the method needs and does not have.
func requireProof(method string, proof secondfactor.Proof) error {
	if method == session.Passkey {
		if len(proof.Assertion) == 0 {
			return apperr.Invalid(apperr.Field{Pointer: "/credential", Code: apperr.ValidationRequired, Message: "The credential is required."})
		}
		return nil
	}
	if proof.Code == "" {
		return codeRequired()
	}
	return nil
}

// passkeyRefused is the refusal of an assertion, whatever is wrong with it.
func passkeyRefused() error {
	return apperr.New(apperr.AuthInvalidSecondStep, "The passkey was not accepted.")
}
