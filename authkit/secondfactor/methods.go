package secondfactor

import (
	"context"
	"errors"
	"uuid"

	"github.com/Chezrush/AREA/authkit/secondfactor/passkey"
	"github.com/Chezrush/AREA/authkit/secondfactor/recovery"
	"github.com/Chezrush/AREA/authkit/secondfactor/totp"
	"github.com/Chezrush/AREA/authkit/session"
)

// TOTP is the method of the authenticator application.
func TOTP(authenticator *totp.Authenticator) TOTPMethod { return TOTPMethod{authenticator} }

// TOTPMethod is the [Method] made by [TOTP].
type TOTPMethod struct{ authenticator *totp.Authenticator }

// Name is session.TOTP.
func (TOTPMethod) Name() string { return session.TOTP }

// Enrolled says whether TOTP is enabled.
func (m TOTPMethod) Enrolled(ctx context.Context, userID uuid.UUID) (bool, error) {
	status, err := m.authenticator.Status(ctx, userID)
	return status.Enabled, err
}

// Pass checks a code of the application.
func (m TOTPMethod) Pass(ctx context.Context, userID uuid.UUID, proof Proof, open Opener) error {
	err := m.authenticator.Verify(ctx, userID, proof.Code)
	if errors.Is(err, totp.ErrInvalidCode) || errors.Is(err, totp.ErrNotEnabled) {
		return ErrRefused
	}
	if err != nil {
		return err
	}
	return open(ctx, nil)
}

// Passkeys is the method of a passkey or security key, on the host of its relying party.
func Passkeys(passkeys *passkey.Passkeys) PasskeyMethod { return PasskeyMethod{passkeys} }

// PasskeyMethod is the [Method] made by [Passkeys].
type PasskeyMethod struct{ passkeys *passkey.Passkeys }

// Name is session.Passkey.
func (PasskeyMethod) Name() string { return session.Passkey }

// Enrolled says whether the account has a passkey that it may use on this host.
func (m PasskeyMethod) Enrolled(ctx context.Context, userID uuid.UUID) (bool, error) {
	return m.passkeys.Usable(ctx, userID)
}

// Pass checks an assertion made for the challenge of the sign-in.
func (m PasskeyMethod) Pass(ctx context.Context, userID uuid.UUID, proof Proof, open Opener) error {
	err := m.passkeys.VerifySecondStep(ctx, userID, proof.challenge, proof.Assertion)
	if errors.Is(err, passkey.ErrRejected) || errors.Is(err, passkey.ErrNoCeremony) || errors.Is(err, passkey.ErrStaffNeedsTOTP) {
		return ErrRefused
	}
	if err != nil {
		return err
	}
	return open(ctx, nil)
}

// RecoveryCodes is the method that stands in for a lost factor.
func RecoveryCodes(codes *recovery.Codes) RecoveryMethod { return RecoveryMethod{codes} }

// RecoveryMethod is the [Method] made by [RecoveryCodes].
type RecoveryMethod struct{ codes *recovery.Codes }

// Name is session.RecoveryCode.
func (RecoveryMethod) Name() string { return session.RecoveryCode }

// Enrolled says whether a recovery code can be used.
func (m RecoveryMethod) Enrolled(ctx context.Context, userID uuid.UUID) (bool, error) {
	return m.codes.Usable(ctx, userID)
}

// Pass uses up a recovery code with the session.
func (m RecoveryMethod) Pass(ctx context.Context, userID uuid.UUID, proof Proof, open Opener) error {
	err := m.codes.Use(ctx, userID, proof.Code, open)
	if errors.Is(err, recovery.ErrInvalidCode) {
		return ErrRefused
	}
	return err
}
