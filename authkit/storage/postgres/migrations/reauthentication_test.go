package migrations_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/Chezrush/AREA/authkit/internal/pgtest"
	"github.com/Chezrush/AREA/authkit/storage/postgres/migrations"
)

// A session opened before the column exists has no re-authentication: it is judged on its age.
func TestTheReauthenticationColumnGoesUpAndDown(t *testing.T) {
	const version = 20261229130000
	ctx := context.Background()
	pool := pgtest.NewPool(t)
	sqlDB := stdlib.OpenDBFromPool(pool)
	defer func() { _ = sqlDB.Close() }()
	provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.UpTo(ctx, version-1); err != nil {
		t.Fatalf("up to the previous version: %v", err)
	}
	if _, err := pool.Exec(ctx, `
INSERT INTO users (id, email, password_hash) VALUES (uuidv7(), 'ada@example.org', 'hash');
INSERT INTO sessions (id, user_id, token_hash, expires_at)
SELECT uuidv7(), id, sha256('token'), now() + interval '6 days' FROM users`); err != nil {
		t.Fatalf("insert an old session: %v", err)
	}

	if _, err := provider.UpTo(ctx, version); err != nil {
		t.Fatalf("up: %v", err)
	}
	var none bool
	if err := pool.QueryRow(ctx, `SELECT reauthenticated_at IS NULL FROM sessions`).Scan(&none); err != nil || !none {
		t.Fatalf("the old session after up: %t, %v", none, err)
	}

	if _, err := provider.DownTo(ctx, version-1); err != nil {
		t.Fatalf("down: %v", err)
	}
	var left int
	if err := pool.QueryRow(ctx, `
SELECT count(*) FROM information_schema.columns WHERE table_name = 'sessions' AND column_name = 'reauthenticated_at'`).Scan(&left); err != nil || left != 0 {
		t.Fatalf("%d columns after down, %v", left, err)
	}
}
