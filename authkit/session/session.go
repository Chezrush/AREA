// Package session opens, checks and closes sessions (ADR 0027). A session is named by an opaque
// token, of which the store keeps only a hash. It slides: each use extends it, up to a hard
// maximum counted from its opening.
package session

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/Chezrush/AREA/authkit/principal"
	"github.com/Chezrush/AREA/authkit/storage"
	"github.com/Chezrush/AREA/authkit/verification"
)

// ErrNoSession means that no live session has this token: it is unknown, expired or closed.
var ErrNoSession = errors.New("there is no live session")

// ErrBackOfficeRefused means that a back-office session is only for a member of the staff who passed
// a second step. A sign-in answers it as it would a wrong password.
var ErrBackOfficeRefused = storage.ErrBackOfficeRefused

// Level is the assurance level of a session.
type Level int

// The assurance levels.
const (
	OneStep  Level = 1 // whatever signed the user in, alone
	TwoSteps Level = 2 // then a second factor
)

// SecondFactor is the second step of a session.
type SecondFactor = storage.SecondFactor

// The methods of a second step.
const (
	TOTP         = "totp"
	Passkey      = "passkey"
	RecoveryCode = "recovery_code"
)

// touchEvery bounds how often a use is written. A shorter idle lifetime divided
// by touchShare is used instead, so that a use is never missed for long.
const (
	touchEvery = time.Minute
	touchShare = 10
)

// Lifetimes are the limits of a session.
type Lifetimes struct {
	Idle time.Duration // a session unused for this long is over
	Max  time.Duration // a session this old is over, however much it is used
}

// Settings are the lifetimes of the sessions.
type Settings struct {
	User       Lifetimes // of the sessions of the product
	BackOffice Lifetimes // of those opened for the back-office
}

// Clock is the time source.
type Clock interface{ Now() time.Time }

// Sessions runs the use cases.
type Sessions struct {
	store    storage.Sessions
	tokens   verification.Secrets
	clock    Clock
	settings Settings
}

// New returns the use cases.
func New(store storage.Sessions, tokens verification.Secrets, clock Clock, settings Settings) *Sessions {
	return &Sessions{store: store, tokens: tokens, clock: clock, settings: settings}
}

// Opened is a session just opened.
type Opened struct {
	Token     string    // the secret of the client, given only here
	ExpiresAt time.Time // unless the session is used before
	// MaxExpiresAt is when the session ends at the latest: how long a client may
	// have to keep the token.
	MaxExpiresAt time.Time
	BackOffice   bool // the kind of session that was opened
}

// Opening is the session to open, for a user whose identity has been checked.
type Opening struct {
	UserID uuid.UUID
	// BackOffice gives the shorter lifetimes of the back-office. It is kept with
	// the session: an account has both kinds.
	BackOffice   bool
	SecondFactor *SecondFactor // nil gives a session of one step
	// ChallengeID is the login challenge that this session uses up, zero without one.
	ChallengeID uuid.UUID
}

// Open starts a session.
func (s *Sessions) Open(ctx context.Context, opening Opening) (Opened, error) {
	if opening.BackOffice && opening.SecondFactor == nil {
		return Opened{}, ErrBackOfficeRefused
	}
	lifetimes := s.lifetimes(opening.BackOffice)
	token := verification.New(s.tokens)
	now := s.clock.Now()
	opened := Opened{Token: token.Value, MaxExpiresAt: now.Add(lifetimes.Max), BackOffice: opening.BackOffice}
	opened.ExpiresAt = earliest(now.Add(lifetimes.Idle), opened.MaxExpiresAt)
	err := s.store.CreateSession(ctx, storage.NewSession{
		ID:           uuid.NewV7(),
		UserID:       opening.UserID,
		TokenHash:    token.Hash,
		CreatedAt:    now,
		ExpiresAt:    opened.ExpiresAt,
		BackOffice:   opening.BackOffice,
		SecondFactor: opening.SecondFactor,
		ChallengeID:  opening.ChallengeID,
	})
	if err != nil {
		return Opened{}, fmt.Errorf("open session: %w", err)
	}
	return opened, nil
}

// Session is a live session.
type Session struct {
	User         storage.User
	ExpiresAt    time.Time // unless the session is used before
	BackOffice   bool      // opened for the back-office
	Level        Level
	SecondFactor *SecondFactor    // nil at OneStep
	Roles        []principal.Role // those of the account now, none for a user of the product
}

// Validate returns the live session of a token and records that it was used.
func (s *Sessions) Validate(ctx context.Context, token string) (Session, error) {
	if !verification.Plausible(token) {
		return Session{}, ErrNoSession
	}
	hash := s.tokens.HashToken(token)
	now := s.clock.Now()
	stored, err := s.store.Session(ctx, hash, now)
	if errors.Is(err, storage.ErrNotFound) {
		return Session{}, ErrNoSession
	}
	if err != nil {
		return Session{}, fmt.Errorf("validate session: %w", err)
	}
	lifetimes := s.lifetimes(stored.BackOffice)
	// The stored expiry was computed with the lifetimes of the last use, which
	// may have been longer than those of today.
	end := stored.CreatedAt.Add(lifetimes.Max)
	expiresAt := earliest(stored.ExpiresAt, stored.LastUsedAt.Add(lifetimes.Idle), end)
	if !now.Before(expiresAt) {
		return Session{}, ErrNoSession
	}
	if now.Sub(stored.LastUsedAt) >= min(touchEvery, lifetimes.Idle/touchShare) {
		expiresAt = earliest(now.Add(lifetimes.Idle), end)
		err := s.store.UseSession(ctx, hash, now, expiresAt)
		if errors.Is(err, storage.ErrNotFound) {
			return Session{}, ErrNoSession
		}
		if err != nil {
			return Session{}, fmt.Errorf("validate session: %w", err)
		}
	}
	return Session{
		User:         stored.User,
		ExpiresAt:    expiresAt,
		BackOffice:   stored.BackOffice,
		Level:        Level(stored.AssuranceLevel),
		SecondFactor: stored.SecondFactor,
		Roles:        stored.Roles,
	}, nil
}

// Close ends the session of a token. Closing it again succeeds.
func (s *Sessions) Close(ctx context.Context, token string) error {
	if !verification.Plausible(token) {
		return nil
	}
	if err := s.store.DeleteSession(ctx, s.tokens.HashToken(token)); err != nil {
		return fmt.Errorf("close session: %w", err)
	}
	return nil
}

func (s *Sessions) lifetimes(backOffice bool) Lifetimes {
	if backOffice {
		return s.settings.BackOffice
	}
	return s.settings.User
}

func earliest(first time.Time, others ...time.Time) time.Time {
	for _, other := range others {
		if other.Before(first) {
			first = other
		}
	}
	return first
}
