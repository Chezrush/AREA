package storage

import (
	"context"
	"time"
	"uuid"
)

// EnrolmentLimits bound the e-mail codes of one account.
type EnrolmentLimits struct {
	MaxAttempts   int // codes tried during AttemptWindow
	AttemptWindow time.Duration
	MinDelay      time.Duration // between two codes sent
	MaxSends      int           // codes sent during SendWindow
	SendWindow    time.Duration
}

// EnrolmentHeldError refuses a new challenge until RetryAt: a limit is reached, or a challenge
// whose code was accepted is still live.
type EnrolmentHeldError struct{ RetryAt time.Time }

func (e EnrolmentHeldError) Error() string { return "no new enrolment challenge for this account yet" }

// NewEnrolmentChallenge is a challenge of a first enrolment to store: digests, never the token
// nor the code.
type NewEnrolmentChallenge struct {
	UserID    uuid.UUID
	TokenHash []byte
	CodeHash  []byte // of the code sent by e-mail
	CreatedAt time.Time
	ExpiresAt time.Time
	// BackOffice says that the sign-in asked for a back-office session.
	BackOffice bool
}

// EnrolmentChallenge is a live challenge and its account.
type EnrolmentChallenge struct {
	User       User
	Verified   bool // the e-mail code was accepted
	BackOffice bool
}

// EnrolmentChallenges keeps what a right password opens for an account that has to enroll a second
// factor, at most one per account.
type EnrolmentChallenges interface { //nolint:iface // the port that the adapters implement and the services consume
	// CreateEnrolmentChallenge replaces the challenge of the account and returns its language. The
	// attempts and the codes sent carry over. It returns an EnrolmentHeldError, and stores nothing,
	// when a limit is reached or a challenge with an accepted code is still live.
	CreateEnrolmentChallenge(ctx context.Context, challenge NewEnrolmentChallenge, limits EnrolmentLimits) (locale string, err error)
	// TryEnrolmentCode counts an attempt on the e-mail code of a challenge that expires after now,
	// and marks it accepted when codeHash is its own, which moves its expiry to expiresAt. It
	// returns ErrNotFound when there is no such challenge, when its code was already accepted or
	// when it already had maxAttempts.
	TryEnrolmentCode(ctx context.Context, tokenHash, codeHash []byte, now, expiresAt time.Time, maxAttempts int) (EnrolmentChallenge, error)
	// EnrolmentChallenge returns ErrNotFound when no challenge that expires after now has this token.
	EnrolmentChallenge(ctx context.Context, tokenHash []byte, now time.Time) (EnrolmentChallenge, error)
	// EndEnrolment removes the challenge of a token and every session of its account, before the
	// session of the enrollment is opened. It succeeds when there is nothing to delete.
	EndEnrolment(ctx context.Context, userID uuid.UUID, tokenHash []byte) error
}
