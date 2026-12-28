package app

import (
	"context"

	"github.com/Chezrush/AREA/authkit/secondfactor/passkey"
	"github.com/Chezrush/AREA/authkit/secondfactor/totp"
)

// totpIssuer is the name that an authenticator application shows next to an account.
const totpIssuer = "AREA"

// Factors is what protects an account besides its password.
type Factors struct {
	TOTP          totp.Status
	RecoveryCodes int  // codes left
	SecondStep    bool // signing in asks for a second step
	Passkeys      []passkey.Passkey
}

// Factors returns the second factors of the user of a session.
func (a *Accounts) Factors(ctx context.Context, token string) (Factors, error) {
	live, err := a.sessions.Validate(ctx, token)
	if err != nil {
		return Factors{}, apiError(err)
	}
	status, err := a.totp.Status(ctx, live.User.ID)
	if err != nil {
		return Factors{}, apiError(err)
	}
	left, err := a.codes.Remaining(ctx, live.User.ID)
	if err != nil {
		return Factors{}, apiError(err)
	}
	required, err := a.second.Required(ctx, live.User.ID)
	if err != nil {
		return Factors{}, apiError(err)
	}
	passkeys, err := a.passkeys.List(ctx, live.User.ID)
	if err != nil {
		return Factors{}, apiError(err)
	}
	return Factors{TOTP: status, RecoveryCodes: left, SecondStep: required, Passkeys: passkeys}, nil
}

// StartTOTPEnrolment gives a new secret to an authenticator application, this once. It asks for a
// recent authentication.
func (a *Accounts) StartTOTPEnrolment(ctx context.Context, token string) (totp.Enrolment, error) {
	user, err := a.RequireRecentAuth(ctx, token)
	if err != nil {
		return totp.Enrolment{}, err
	}
	enrolment, err := a.totp.Start(ctx, user.ID, user.Email)
	return enrolment, apiError(err)
}

// ConfirmTOTPEnrolment enables TOTP with a code of the application and returns the recovery
// codes, this once. It asks for a recent authentication: without one, a stolen session could try
// codes on a pending enrolment.
func (a *Accounts) ConfirmTOTPEnrolment(ctx context.Context, token, code string) ([]string, error) {
	user, err := a.RequireRecentAuth(ctx, token)
	if err != nil {
		return nil, err
	}
	codes, err := a.totp.Confirm(ctx, user.ID, code)
	return codes, apiError(err)
}

// DisableTOTP removes the authenticator application, and the recovery codes unless a passkey is
// left. It asks for a recent authentication.
func (a *Accounts) DisableTOTP(ctx context.Context, token string) error {
	user, err := a.RequireRecentAuth(ctx, token)
	if err != nil {
		return err
	}
	return apiError(a.totp.Disable(ctx, user.ID))
}

// RegenerateRecoveryCodes replaces the recovery codes and returns the new ones, this once. It
// asks for a recent authentication.
func (a *Accounts) RegenerateRecoveryCodes(ctx context.Context, token string) ([]string, error) {
	user, err := a.RequireRecentAuth(ctx, token)
	if err != nil {
		return nil, err
	}
	codes, err := a.codes.Regenerate(ctx, user.ID)
	return codes, apiError(err)
}
