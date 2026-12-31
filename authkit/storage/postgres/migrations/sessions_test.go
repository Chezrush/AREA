package migrations_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/Chezrush/AREA/authkit/internal/pgtest"
	"github.com/Chezrush/AREA/authkit/storage/postgres/migrations"
)

// A session opened before the second step was recorded stays valid: same expiry, level 1, and a
// last use that does not count it as abandoned.
func TestAnExistingSessionSurvivesTheAssuranceColumns(t *testing.T) {
	const version = 20261229100000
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
	var live bool
	if err := pool.QueryRow(ctx, `
SELECT expires_at > now() + interval '5 days' AND last_used_at > now() - interval '1 minute'
   AND NOT back_office AND aal = 1 AND second_factor_at IS NULL AND second_factor_method IS NULL
FROM sessions`).Scan(&live); err != nil || !live {
		t.Fatalf("the old session after up: %t, %v", live, err)
	}

	if _, err := provider.DownTo(ctx, version-1); err != nil {
		t.Fatalf("down: %v", err)
	}
	var left int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM sessions`).Scan(&left); err != nil || left != 1 {
		t.Fatalf("%d sessions after down, %v", left, err)
	}
}
