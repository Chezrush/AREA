package storage

import (
	"context"
	"time"
	"uuid"
)

// NewPasswordReset is a password reset to store: the hash of its token, never the token.
type NewPasswordReset struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	TokenHash []byte
	CreatedAt time.Time
	ExpiresAt time.Time
}

// PasswordResets keeps the password resets, at most one per account.
type PasswordResets interface {
	// SavePasswordReset replaces the reset of the account. It returns ErrNotFound, and saves
	// nothing, for a member of the staff without TOTP; the two methods below then refuse a token
	// issued before the account became one.
	SavePasswordReset(ctx context.Context, reset NewPasswordReset) error
	// PasswordResetUser returns the account of a live and unused token, or ErrNotFound.
	PasswordResetUser(ctx context.Context, tokenHash []byte, now time.Time) (User, error)
	// ResetPassword uses up a live token, sets the password of its account and closes every
	// session, login and enrollment challenge and pending ceremony of it, all at once. The second factors are not
	// touched. It returns ErrNotFound, and changes nothing, when the token is not live.
	ResetPassword(ctx context.Context, tokenHash []byte, passwordHash string, now time.Time) (User, error)
}
