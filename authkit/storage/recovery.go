package storage

import (
	"context"
	"time"
	"uuid"
)

// SessionCreator stores a new session.
type SessionCreator interface {
	CreateSession(ctx context.Context, session NewSession) error
}

// RecoveryCodes keeps the hashes of the recovery codes.
type RecoveryCodes interface { //nolint:iface // the port that the adapters implement and the services consume
	// ReplaceRecoveryCodes deletes the codes of an account and stores new ones. It returns
	// ErrNotFound when the account has no second factor enabled.
	ReplaceRecoveryCodes(ctx context.Context, userID uuid.UUID, codeHashes [][]byte, now time.Time) error
	// CountRecoveryCodes returns how many codes of an account are left.
	CountRecoveryCodes(ctx context.Context, userID uuid.UUID) (int, error)
	// UseRecoveryCode marks an unused code of the account as used, then calls then in the same
	// transaction: the mark and what then stores through tx are kept together, or not at all. then
	// must use no other connection, or concurrent uses can exhaust the pool. It returns
	// ErrNotFound when there is no such unused code, and then is not called. A second use of the
	// same code waits for the first.
	UseRecoveryCode(ctx context.Context, userID uuid.UUID, codeHash []byte, now time.Time, then func(ctx context.Context, tx SessionCreator) error) error
}
