package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Chezrush/AREA/authkit/events"
	"github.com/Chezrush/AREA/authkit/storage"
	"github.com/Chezrush/AREA/authkit/storage/postgres"
)

// jobs records the events it is asked to enqueue.
type jobs struct {
	ids []uuid.UUID
	err error
}

func (j *jobs) EnqueueTx(_ context.Context, _ pgx.Tx, id uuid.UUID) error {
	j.ids = append(j.ids, id)
	return j.err
}

func emit(ctx context.Context, pool *pgxpool.Pool, q postgres.Queue, e events.Event) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		return postgres.NewOutbox(q).Emit(ctx, tx, e)
	})
}

func countEvents(t *testing.T, pool *pgxpool.Pool) (n int) {
	t.Helper()
	if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM outbox_events").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestOutboxWritesOneEventPerKindAndKey(t *testing.T) {
	ctx := t.Context()
	pool, queries := newStore(t)
	user := createUser(t, queries, "ada@example.org")
	want := events.Event{
		Kind: events.RoleChanged, UserID: user.ID.Bytes, Key: "audit-1",
		RolesAdded: []string{"support"}, RolesRemoved: []string{"ops"}, OccurredAt: now,
	}
	if _, err := pool.Exec(ctx, "UPDATE users SET locale = 'fr'"); err != nil {
		t.Fatal(err)
	}
	q := &jobs{}
	for range 2 {
		if err := emit(ctx, pool, q, want); err != nil {
			t.Fatal(err)
		}
	}
	if len(q.ids) != 1 || countEvents(t, pool) != 1 {
		t.Fatalf("jobs %d, events %d, want one of each", len(q.ids), countEvents(t, pool))
	}

	store := postgres.New(pool)
	got, err := store.Event(ctx, q.ids[0])
	if err != nil {
		t.Fatal(err)
	}
	want.ID = q.ids[0]
	if diff := cmp.Diff(events.Pending{Event: want, Email: "ada@example.org", Locale: "fr"}, got); diff != "" {
		t.Fatalf("event (-want +got):\n%s", diff)
	}
	if err := store.MarkEventHandled(ctx, want.ID, now); err != nil {
		t.Fatal(err)
	}
	if got, err = store.Event(ctx, want.ID); err != nil || !got.Handled {
		t.Fatalf("handled %v, %v", got.Handled, err)
	}

	// The account takes its events with it.
	if _, err := pool.Exec(ctx, "DELETE FROM users"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Event(ctx, want.ID); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("err = %v, want not found", err)
	}
}

func TestOutboxFailures(t *testing.T) {
	ctx := t.Context()
	pool, queries := newStore(t)
	user := createUser(t, queries, "ada@example.org")
	valid := events.Event{Kind: events.FactorReset, UserID: user.ID.Bytes, Key: "k", OccurredAt: now}

	boom := errors.New("boom")
	if err := emit(ctx, pool, &jobs{err: boom}, valid); !errors.Is(err, boom) {
		t.Fatalf("enqueue: err = %v", err)
	}
	invalid := valid
	invalid.Key = ""
	if err := emit(ctx, pool, &jobs{}, invalid); !errors.Is(err, events.ErrInvalid) {
		t.Fatalf("invalid: err = %v", err)
	}
	unknown := valid
	unknown.UserID = uuid.NewV7()
	if err := emit(ctx, pool, &jobs{}, unknown); pgCode(err) != "23503" {
		t.Fatalf("unknown user: err = %v", err)
	}
	if n := countEvents(t, pool); n != 0 {
		t.Fatalf("events = %d, want none", n)
	}
}

func TestASecondFactorChangeIsReportedWithIt(t *testing.T) {
	ctx := t.Context()
	pool, plain := newStore(t)
	user := uuid.UUID(createUser(t, plain, "ada@example.org").ID.Bytes)
	q := &jobs{}
	store := postgres.New(pool).WithOutbox(postgres.NewOutbox(q))
	confirm := func() error {
		pending := storage.TOTPCredential{UserID: user, SecretSealed: []byte("sealed"), KeyID: "key", CreatedAt: now}
		if err := store.SavePendingTOTP(ctx, pending); err != nil {
			t.Fatal(err)
		}
		return store.ConfirmTOTP(ctx, pending, 1, [][]byte{[]byte("code")}, now)
	}

	q.err = errors.New("queue is down")
	if err := confirm(); err == nil {
		t.Fatal("confirmed without its event")
	}
	if credential, err := store.TOTPCredential(ctx, user); err != nil || !credential.ConfirmedAt.IsZero() || countEvents(t, pool) != 0 {
		t.Fatalf("the failed confirmation was kept: %v", err)
	}
	q.err = nil
	if err := confirm(); err != nil {
		t.Fatal(err)
	}
	if err := store.DeleteTOTP(ctx, user, now); err != nil {
		t.Fatal(err)
	}
	for _, id := range q.ids[1:] {
		event, err := store.Event(ctx, id)
		if err != nil || event.UserID != user || !event.OccurredAt.Equal(now) {
			t.Fatalf("Event() = %+v, %v", event, err)
		}
	}
	if countEvents(t, pool) != 2 {
		t.Fatalf("%d events, want one per change", countEvents(t, pool))
	}
}

// The removal of a passkey says whether another factor is left.
func TestAPasskeyChangeIsReportedWithIt(t *testing.T) {
	ctx := t.Context()
	pool, plain := newStore(t)
	user := uuid.UUID(createUser(t, plain, "ada@example.org").ID.Bytes)
	q := &jobs{}
	store := postgres.New(pool).WithOutbox(postgres.NewOutbox(q))
	add := func(credential string) uuid.UUID {
		passkey := storage.Passkey{
			ID: uuid.NewV7(), UserID: user, RPID: "localhost", CredentialID: []byte(credential),
			PublicKey: []byte("key"), Name: credential, CreatedAt: now,
		}
		if _, err := store.CreatePasskey(ctx, passkey, [][]byte{[]byte("code")}); err != nil {
			t.Fatal(err)
		}
		return passkey.ID
	}

	first, second := add("first"), add("second")
	remove := func(id uuid.UUID) {
		if err := store.DeletePasskey(ctx, user, "localhost", id, false, now); err != nil {
			t.Fatal(err)
		}
	}
	remove(first)
	// A secret that was never confirmed is no factor: the codes go with the last passkey.
	pending := storage.TOTPCredential{UserID: user, SecretSealed: []byte("sealed"), KeyID: "key", CreatedAt: now}
	if err := store.SavePendingTOTP(ctx, pending); err != nil {
		t.Fatal(err)
	}
	remove(second)
	var codes int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM recovery_codes").Scan(&codes); err != nil || codes != 0 {
		t.Fatalf("%d recovery codes left, %v", codes, err)
	}

	var got []events.Kind
	var remains []bool
	for _, id := range q.ids {
		event, err := store.Event(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		got, remains = append(got, event.Kind), append(remains, event.FactorRemains)
	}
	want := []events.Kind{events.PasskeyAdded, events.PasskeyAdded, events.PasskeyRemoved, events.PasskeyRemoved}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Fatalf("events (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]bool{false, false, true, false}, remains); diff != "" {
		t.Fatalf("factor remains (-want +got):\n%s", diff)
	}
}

func TestAPasswordResetIsReportedWithIt(t *testing.T) {
	ctx := t.Context()
	pool, plain := newStore(t)
	user := uuid.UUID(createUser(t, plain, "ada@example.org").ID.Bytes)
	q := &jobs{err: errors.New("queue is down")}
	store := postgres.New(pool).WithOutbox(postgres.NewOutbox(q))
	reset := storage.NewPasswordReset{ID: uuid.NewV7(), UserID: user, TokenHash: hashOf("link"), CreatedAt: now, ExpiresAt: now.Add(time.Hour)}
	if err := store.SavePasswordReset(ctx, reset); err != nil {
		t.Fatal(err)
	}

	if _, err := store.ResetPassword(ctx, reset.TokenHash, "new hash", now); err == nil {
		t.Fatal("reset without its event")
	}
	if _, err := store.PasswordResetUser(ctx, reset.TokenHash, now); err != nil || countEvents(t, pool) != 0 {
		t.Fatalf("the failed reset used up the token: %v", err)
	}
	q.ids, q.err = nil, nil
	if _, err := store.ResetPassword(ctx, reset.TokenHash, "new hash", now); err != nil {
		t.Fatal(err)
	}
	event, err := store.Event(ctx, q.ids[0])
	if err != nil || event.Kind != events.PasswordChanged || event.UserID != user {
		t.Fatalf("Event() = %+v, %v", event, err)
	}
	if _, err := store.ResetPassword(ctx, reset.TokenHash, "other", now); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("second use: %v", err)
	}
}
