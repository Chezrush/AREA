package session_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Chezrush/AREA/authkit/session"
	"github.com/Chezrush/AREA/authkit/storage"
)

const window = 10 * time.Minute

var errWrongProof = errors.New("wrong proof")

// proof is accepted when its err is nil. It records whom it was checked for.
type proof struct {
	err  error
	seen *storage.User
}

func (p proof) Verify(_ context.Context, user storage.User) error {
	if p.seen != nil {
		*p.seen = user
	}
	return p.err
}

func (f *fixture) reauthentication(store storage.Reauthentications) *session.Reauthentication {
	return session.NewReauthentication(f.sessions, store, window)
}

func requireRecent(t *testing.T, r *session.Reauthentication, token string, want error) {
	t.Helper()
	if _, err := r.RequireRecent(context.Background(), token); !errors.Is(err, want) {
		t.Fatalf("RequireRecent() = %v, want %v", err, want)
	}
}

func TestAnOpeningIsAProofForTheWindow(t *testing.T) {
	f := newFixture(t)
	r := f.reauthentication(f.store)
	opened := f.open(t, session.Opening{})

	f.clock.advance(window - time.Second)
	got, err := r.RequireRecent(context.Background(), opened.Token)
	if err != nil || got.User.ID != f.user.ID {
		t.Fatalf("RequireRecent() = %+v, %v", got, err)
	}
	f.clock.advance(time.Second)
	requireRecent(t, r, opened.Token, session.ErrReauthenticationRequired)
	// The session itself is still good.
	f.valid(t, opened.Token)
}

func TestAProofOpensTheWindowAgainForItsSessionOnly(t *testing.T) {
	f := newFixture(t)
	r := f.reauthentication(f.store)
	opened, other := f.open(t, session.Opening{}), f.open(t, session.Opening{})
	f.clock.advance(time.Hour)

	var seen storage.User
	until, err := r.Reauthenticate(context.Background(), opened.Token, proof{seen: &seen})
	if err != nil || !until.Equal(f.clock.now.Add(window)) || seen.ID != f.user.ID {
		t.Fatalf("Reauthenticate() = %v, %v for %v", until, err, seen.ID)
	}
	f.clock.advance(window - time.Second)
	requireRecent(t, r, opened.Token, nil)
	requireRecent(t, r, other.Token, session.ErrReauthenticationRequired)
	f.clock.advance(time.Second)
	requireRecent(t, r, opened.Token, session.ErrReauthenticationRequired)
}

func TestARefusedProofChangesNothing(t *testing.T) {
	f := newFixture(t)
	r := f.reauthentication(f.store)
	opened := f.open(t, session.Opening{})
	f.clock.advance(time.Hour)

	if _, err := r.Reauthenticate(context.Background(), opened.Token, proof{err: errWrongProof}); !errors.Is(err, errWrongProof) {
		t.Fatalf("Reauthenticate() = %v", err)
	}
	var unchanged bool
	if err := f.pool.QueryRow(context.Background(), `SELECT reauthenticated_at IS NULL FROM sessions`).Scan(&unchanged); err != nil || !unchanged {
		t.Fatalf("reauthenticated_at unchanged = %t, %v", unchanged, err)
	}
	requireRecent(t, r, opened.Token, session.ErrReauthenticationRequired)
}

func TestAnUnknownSessionCannotReauthenticate(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	r := f.reauthentication(f.store)
	for _, token := range []string{"", "unknown"} {
		var seen storage.User
		if _, err := r.Reauthenticate(ctx, token, proof{seen: &seen}); !errors.Is(err, session.ErrNoSession) {
			t.Fatalf("Reauthenticate(%q) = %v", token, err)
		}
		if seen != (storage.User{}) {
			t.Fatal("a proof was checked without a session")
		}
		requireRecent(t, r, token, session.ErrNoSession)
	}
	err := f.store.Reauthenticate(ctx, secrets{}.HashToken("closed"), f.clock.now)
	if !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("Reauthenticate() = %v", err)
	}
	if _, err := f.store.AuthenticatedAt(ctx, secrets{}.HashToken("closed")); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("AuthenticatedAt() = %v", err)
	}
}

// unrecorded fails with err on both calls.
type unrecorded struct{ err error }

func (u unrecorded) AuthenticatedAt(context.Context, []byte) (time.Time, error) {
	return time.Time{}, u.err
}

func (u unrecorded) Reauthenticate(context.Context, []byte, time.Time) error { return u.err }

func TestAReauthenticationFailureIsNotARefusal(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	opened := f.open(t, session.Opening{})

	down := errors.New("database is gone")
	broken := f.reauthentication(unrecorded{down})
	if _, err := broken.Reauthenticate(ctx, opened.Token, proof{}); !errors.Is(err, down) {
		t.Fatalf("Reauthenticate() = %v", err)
	}
	requireRecent(t, broken, opened.Token, down)

	// Closed between the check of the session and the next call.
	gone := f.reauthentication(unrecorded{storage.ErrNotFound})
	if _, err := gone.Reauthenticate(ctx, opened.Token, proof{}); !errors.Is(err, session.ErrNoSession) {
		t.Fatalf("Reauthenticate() = %v", err)
	}
	requireRecent(t, gone, opened.Token, session.ErrNoSession)
}
