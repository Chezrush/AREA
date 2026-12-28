package storage

import (
	"context"
	"time"
)

// Reauthentications keeps when the user of a session last proved who they are.
type Reauthentications interface {
	// AuthenticatedAt returns the last proof of a session: its opening, or a later
	// re-authentication. It returns ErrNotFound when the session is gone.
	AuthenticatedAt(ctx context.Context, tokenHash []byte) (time.Time, error)
	// Reauthenticate records a proof given at now. It returns ErrNotFound when no
	// session that expires after now has this token.
	Reauthenticate(ctx context.Context, tokenHash []byte, now time.Time) error
}
