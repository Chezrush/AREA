package storage

import (
	"context"
	"errors"
	"time"
	"uuid"
)

// ErrChallengeSpent refuses to open a second session with one login challenge.
var ErrChallengeSpent = errors.New("the login challenge is already used")

// NewLoginChallenge is a login challenge to store: the hash of its token, never the token.
type NewLoginChallenge struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	TokenHash []byte
	CreatedAt time.Time
	ExpiresAt time.Time
	// BackOffice says that the sign-in asked for a back-office session.
	BackOffice bool
}

// LoginChallenge is a live challenge and its user.
type LoginChallenge struct {
	ID         uuid.UUID
	User       User
	BackOffice bool
}

// LoginChallenges keeps what a right password opens before the second step. A challenge is used up
// by the session that names it (NewSession.ChallengeID).
type LoginChallenges interface { //nolint:iface // the port that the adapters implement and the services consume
	CreateLoginChallenge(ctx context.Context, challenge NewLoginChallenge) error
	// TryLoginChallenge counts an attempt and returns the challenge. It returns ErrNotFound when no
	// challenge that expires after now has this token, or when it already had maxAttempts.
	TryLoginChallenge(ctx context.Context, tokenHash []byte, now time.Time, maxAttempts int) (LoginChallenge, error)
	// LoginChallenge returns the same challenge without counting an attempt.
	LoginChallenge(ctx context.Context, tokenHash []byte, now time.Time, maxAttempts int) (LoginChallenge, error)
}
