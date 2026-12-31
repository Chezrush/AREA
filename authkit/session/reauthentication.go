package session

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Chezrush/AREA/authkit/storage"
)

// ErrReauthenticationRequired means that the session is live but its user has
// not proved who they are recently enough for a sensitive action.
var ErrReauthenticationRequired = errors.New("a recent re-authentication is required")

// Proof is one way for the user of a session to show again who they are: a
// password today, a second factor with its own implementation.
type Proof interface {
	// Verify returns nil when the proof is that of user.
	Verify(ctx context.Context, user storage.User) error
}

// Reauthentication guards sensitive actions: a session alone, which may have
// been stolen, is not enough for them.
type Reauthentication struct {
	sessions *Sessions
	store    storage.Reauthentications
	window   time.Duration
}

// NewReauthentication returns the use cases. A proof is recent during window.
func NewReauthentication(sessions *Sessions, store storage.Reauthentications, window time.Duration) *Reauthentication {
	return &Reauthentication{sessions: sessions, store: store, window: window}
}

// Reauthenticate checks a proof of the user of a session and records it. It
// returns until when the proof is recent. A refused proof changes nothing, and
// its error is returned wrapped.
func (r *Reauthentication) Reauthenticate(ctx context.Context, token string, proof Proof) (time.Time, error) {
	live, err := r.sessions.Validate(ctx, token)
	if err != nil {
		return time.Time{}, err
	}
	if err := proof.Verify(ctx, live.User); err != nil {
		return time.Time{}, fmt.Errorf("reauthenticate: %w", err)
	}
	now := r.sessions.clock.Now()
	err = r.store.Reauthenticate(ctx, r.sessions.tokens.HashToken(token), now)
	if errors.Is(err, storage.ErrNotFound) {
		return time.Time{}, ErrNoSession
	}
	if err != nil {
		return time.Time{}, fmt.Errorf("reauthenticate: %w", err)
	}
	return now.Add(r.window), nil
}

// RequireRecent returns the live session of a token when its user proved who
// they are less than the window ago, at the opening or since.
func (r *Reauthentication) RequireRecent(ctx context.Context, token string) (Session, error) {
	live, err := r.sessions.Validate(ctx, token)
	if err != nil {
		return Session{}, err
	}
	at, err := r.store.AuthenticatedAt(ctx, r.sessions.tokens.HashToken(token))
	if errors.Is(err, storage.ErrNotFound) {
		return Session{}, ErrNoSession
	}
	if err != nil {
		return Session{}, fmt.Errorf("require a recent authentication: %w", err)
	}
	if !r.sessions.clock.Now().Before(at.Add(r.window)) {
		return Session{}, ErrReauthenticationRequired
	}
	return live, nil
}
