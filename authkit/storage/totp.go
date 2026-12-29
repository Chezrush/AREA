package storage

import (
	"context"
	"errors"
	"time"
	"uuid"
)

// ErrTOTPEnabled is the refusal to replace the confirmed TOTP secret of an account.
var ErrTOTPEnabled = errors.New("totp is already enabled")

// TOTPCredential is the TOTP secret of an account, as stored: sealed, never in clear.
type TOTPCredential struct {
	UserID       uuid.UUID
	SecretSealed []byte
	KeyID        string    // names the key that sealed the secret
	ConfirmedAt  time.Time // zero while the enrolment is pending
	CreatedAt    time.Time
}

// TOTP keeps the TOTP secrets, at most one per account.
type TOTP interface { //nolint:iface // the port that the adapters implement and the services consume
	// TOTPCredential returns ErrNotFound when the account has no secret, pending or confirmed.
	TOTPCredential(ctx context.Context, userID uuid.UUID) (TOTPCredential, error)
	// SavePendingTOTP stores a secret that is not confirmed yet, in place of a pending one. It
	// returns ErrTOTPEnabled when the account has a confirmed one.
	SavePendingTOTP(ctx context.Context, pending TOTPCredential) error
	// ConfirmTOTP confirms the pending secret that is still credential.SecretSealed, records step
	// as used, replaces the recovery codes and reports the change, all or nothing. It returns ErrNotFound when that
	// secret is no longer pending.
	ConfirmTOTP(ctx context.Context, credential TOTPCredential, step int64, codeHashes [][]byte, now time.Time) error
	// UseTOTPStep records a time step of a confirmed secret. It returns ErrNotFound when that
	// step or a later one was already recorded, so a code works once.
	UseTOTPStep(ctx context.Context, userID uuid.UUID, step int64) error
	// ReopenTOTP uses up a recovery code and puts pending in place of the secret of the account,
	// confirmed or not, and ends the sessions of the account, all or nothing. It returns ErrNotFound
	// when the code cannot be used.
	ReopenTOTP(ctx context.Context, pending TOTPCredential, codeHash []byte, now time.Time) error
	// DeleteTOTP removes a confirmed secret, and the recovery codes unless the account has a
	// passkey, and reports the change, all or nothing. It returns ErrNotFound when the account has
	// no confirmed secret.
	DeleteTOTP(ctx context.Context, userID uuid.UUID, now time.Time) error
}
