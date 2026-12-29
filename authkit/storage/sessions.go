package storage

import (
	"context"
	"errors"
	"time"
	"uuid"

	"github.com/Chezrush/AREA/authkit/principal"
)

// ErrBackOfficeRefused refuses a back-office session, or sign-in, to an account that is not one of
// the staff or has not passed a second step.
var ErrBackOfficeRefused = errors.New("this account cannot open a back-office session")

// SecondFactor is the second step of a session.
type SecondFactor struct {
	Method string // "totp", "passkey" or "recovery_code"
	At     time.Time
}

// Session is a session that has not expired, and its user.
type Session struct {
	User       User
	CreatedAt  time.Time
	LastUsedAt time.Time
	ExpiresAt  time.Time
	BackOffice bool // opened for the back-office
	// AssuranceLevel is 2 after a second step, 1 without one.
	AssuranceLevel int
	SecondFactor   *SecondFactor // nil at level 1
	Roles          []principal.Role
}

// NewSession is a session to store: the hash of its token, never the token.
type NewSession struct {
	ID           uuid.UUID
	UserID       uuid.UUID
	TokenHash    []byte
	CreatedAt    time.Time // also its first use, and the last login of the user
	ExpiresAt    time.Time
	BackOffice   bool
	SecondFactor *SecondFactor // nil: assurance level 1
	// ChallengeID is the login challenge that the session uses up, zero without one.
	ChallengeID uuid.UUID
}

// Sessions keeps the sessions.
type Sessions interface {
	// CreateSession returns ErrChallengeSpent, and stores nothing, when the challenge it names is gone,
	// and ErrBackOfficeRefused for a back-office session of an account that may not have one.
	CreateSession(ctx context.Context, session NewSession) error
	// Session returns ErrNotFound when no session that expires after now has this token. It also
	// does for a session of a member of the staff that has no second step, or whose account has no
	// confirmed TOTP (ADR 0027), and for a back-office session of an account that holds no role.
	Session(ctx context.Context, tokenHash []byte, now time.Time) (Session, error)
	// UseSession records a use and the new expiry. It returns ErrNotFound when the
	// session is gone: it never brings one back.
	UseSession(ctx context.Context, tokenHash []byte, now, expiresAt time.Time) error
	// DeleteSession succeeds when there is nothing to delete.
	DeleteSession(ctx context.Context, tokenHash []byte) error
}
