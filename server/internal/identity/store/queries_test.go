// Package store_test checks the identity queries and constraints on a real PostgreSQL.
package store_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/Chezrush/AREA/server/internal/identity/store/db"
	"github.com/Chezrush/AREA/server/internal/identity/store/migrations"
	"github.com/Chezrush/AREA/server/internal/platform/pgtest"
)

var now = time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)

func newStore(t *testing.T) (*pgxpool.Pool, *db.Queries) {
	t.Helper()
	pool := pgtest.NewPool(t)
	sqlDB := stdlib.OpenDBFromPool(pool)
	t.Cleanup(func() { _ = sqlDB.Close() })
	p, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations.FS)
	if err != nil {
		t.Fatalf("goose: %v", err)
	}
	if _, err := p.Up(context.Background()); err != nil {
		t.Fatalf("up: %v", err)
	}
	return pool, db.New(pool)
}

func newID() pgtype.UUID { return pgtype.UUID{Bytes: uuid.NewV7(), Valid: true} }

func at(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

func hashOf(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func createUser(t *testing.T, q *db.Queries, email string) db.User {
	t.Helper()
	user, err := q.CreateUser(context.Background(), db.CreateUserParams{ID: newID(), Email: email, PasswordHash: "hash", Now: at(now)})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	return user
}

func pgCode(err error) string {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		return pgErr.Code
	}
	return ""
}

func TestEmailIsUniqueWhateverItsCase(t *testing.T) {
	ctx := context.Background()
	_, q := newStore(t)
	user := createUser(t, q, "Ada@Example.org")

	_, err := q.CreateUser(ctx, db.CreateUserParams{ID: newID(), Email: "ada@example.ORG", PasswordHash: "hash", Now: at(now)})
	if got := pgCode(err); got != "23505" {
		t.Fatalf("same address: code %q, want 23505 (unique_violation), err %v", got, err)
	}
	found, err := q.GetUserByEmail(ctx, "ADA@example.org")
	if err != nil || found.ID != user.ID || found.Email != "Ada@Example.org" {
		t.Fatalf("GetUserByEmail() = %q, %v, want the address as typed", found.Email, err)
	}
}

func TestConfirmationTokenWorksOnce(t *testing.T) {
	ctx := context.Background()
	_, q := newStore(t)
	user := createUser(t, q, "ada@example.org")
	if user.EmailConfirmedAt.Valid {
		t.Fatal("a new account is already confirmed")
	}
	for _, token := range []string{"first", "second"} {
		if err := q.CreateEmailConfirmation(ctx, db.CreateEmailConfirmationParams{
			ID: newID(), UserID: user.ID, TokenHash: hashOf(token), ExpiresAt: at(now.Add(2 * time.Hour)),
		}); err != nil {
			t.Fatalf("create confirmation: %v", err)
		}
	}

	late := db.ConfirmEmailParams{TokenHash: hashOf("first"), Now: at(now.Add(2 * time.Hour))}
	if _, err := q.ConfirmEmail(ctx, late); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("expired token: err %v, want no rows", err)
	}
	valid := db.ConfirmEmailParams{TokenHash: hashOf("first"), Now: at(now)}
	userID, err := q.ConfirmEmail(ctx, valid)
	if err != nil || userID != user.ID {
		t.Fatalf("valid token: user %v, err %v", userID, err)
	}
	if _, err := q.ConfirmEmail(ctx, valid); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("used token: err %v, want no rows", err)
	}

	// A second pending token keeps the date of the first confirmation.
	if _, err := q.ConfirmEmail(ctx, db.ConfirmEmailParams{TokenHash: hashOf("second"), Now: at(now.Add(time.Hour))}); err != nil {
		t.Fatalf("second token: %v", err)
	}
	got, err := q.GetUserByEmail(ctx, user.Email)
	if err != nil || !got.EmailConfirmedAt.Time.Equal(now) {
		t.Fatalf("confirmed at %v, err %v, want the first confirmation %v", got.EmailConfirmedAt.Time, err, now)
	}
}

func TestSessionEndsOnExpiryAndDeletion(t *testing.T) {
	ctx := context.Background()
	_, q := newStore(t)
	user := createUser(t, q, "ada@example.org")
	expiry := now.Add(time.Hour)
	if err := q.CreateSession(ctx, db.CreateSessionParams{
		ID: newID(), UserID: user.ID, TokenHash: hashOf("session"), ExpiresAt: at(expiry),
	}); err != nil {
		t.Fatalf("create session: %v", err)
	}

	row, err := q.GetSessionUser(ctx, db.GetSessionUserParams{TokenHash: hashOf("session"), Now: at(now)})
	if err != nil || row.ID != user.ID || !row.ExpiresAt.Time.Equal(expiry) {
		t.Fatalf("GetSessionUser() = %v, %v", row, err)
	}
	_, err = q.GetSessionUser(ctx, db.GetSessionUserParams{TokenHash: hashOf("session"), Now: at(expiry)})
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("expired session: err %v, want no rows", err)
	}
	for _, want := range []int64{1, 0} {
		if deleted, err := q.DeleteSession(ctx, hashOf("session")); err != nil || deleted != want {
			t.Fatalf("DeleteSession() = %d, %v, want %d", deleted, err, want)
		}
	}
	_, err = q.GetSessionUser(ctx, db.GetSessionUserParams{TokenHash: hashOf("session"), Now: at(now)})
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("deleted session: err %v, want no rows", err)
	}
}

func TestTokenColumnsHoldA32ByteDigest(t *testing.T) {
	ctx := context.Background()
	_, q := newStore(t)
	user := createUser(t, q, "ada@example.org")
	raw := bytes.Repeat([]byte("a"), 43)

	err := q.CreateSession(ctx, db.CreateSessionParams{ID: newID(), UserID: user.ID, TokenHash: raw, ExpiresAt: at(now)})
	if got := pgCode(err); got != "23514" {
		t.Fatalf("session: code %q, want 23514 (check_violation), err %v", got, err)
	}
	err = q.CreateEmailConfirmation(ctx, db.CreateEmailConfirmationParams{ID: newID(), UserID: user.ID, TokenHash: raw, ExpiresAt: at(now)})
	if got := pgCode(err); got != "23514" {
		t.Fatalf("confirmation: code %q, want 23514, err %v", got, err)
	}
}

func TestDeletingAUserRemovesItsRows(t *testing.T) {
	ctx := context.Background()
	pool, q := newStore(t)
	user := createUser(t, q, "ada@example.org")
	if err := q.CreateSession(ctx, db.CreateSessionParams{ID: newID(), UserID: user.ID, TokenHash: hashOf("s"), ExpiresAt: at(now)}); err != nil {
		t.Fatalf("create session: %v", err)
	}
	if err := q.CreateEmailConfirmation(ctx, db.CreateEmailConfirmationParams{ID: newID(), UserID: user.ID, TokenHash: hashOf("c"), ExpiresAt: at(now)}); err != nil {
		t.Fatalf("create confirmation: %v", err)
	}

	if _, err := pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, user.ID); err != nil {
		t.Fatalf("delete user: %v", err)
	}
	var left int
	if err := pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM sessions) + (SELECT count(*) FROM email_confirmations)`).Scan(&left); err != nil {
		t.Fatal(err)
	}
	if left != 0 {
		t.Fatalf("%d rows left after the user was deleted", left)
	}
}
