package migrations_test

import (
	"context"
	"errors"
	"net/url"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/Chezrush/AREA/authkit/internal/pgtest"
	"github.com/Chezrush/AREA/authkit/storage/postgres/migrations"
)

func TestStatsViewsCountRows(t *testing.T) {
	ctx := context.Background()
	adminURL := pgtest.NewURL(t)
	admin, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = admin.Close(ctx) }()
	// Set up like deploy/compose/db-init.sh does. Roles belong to the whole server, which the
	// tests of this package share.
	if _, err := admin.Exec(ctx, `
DO $$ BEGIN
    CREATE ROLE identity LOGIN PASSWORD 'identity';
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
DO $$ BEGIN
    CREATE ROLE grafana NOLOGIN;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
CREATE SCHEMA identity AUTHORIZATION identity;
ALTER ROLE identity SET search_path = identity`); err != nil {
		t.Fatalf("create the roles: %v", err)
	}
	u, err := url.Parse(adminURL)
	if err != nil {
		t.Fatal(err)
	}
	u.User = url.UserPassword("identity", "identity")
	if err := up(ctx, t, u.String()); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	service, err := pgx.Connect(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = service.Close(ctx) }()
	if _, err := service.Exec(ctx, `
INSERT INTO users (id, email, password_hash, created_at, last_login_at) VALUES
    (gen_random_uuid(), 'a@example.org', 'hash', '2026-12-01 23:30:00+00', now() - interval '1 day'),
    (gen_random_uuid(), 'b@example.org', 'hash', '2026-12-02 00:30:00+01', now() - interval '6 days'),
    (gen_random_uuid(), 'c@example.org', 'hash', '2026-12-02 00:30:00+00', now() - interval '8 days'),
    (gen_random_uuid(), 'd@example.org', 'hash', '2026-12-02 12:00:00+00', NULL);
INSERT INTO sessions (id, user_id, token_hash, created_at, expires_at, last_used_at)
    SELECT gen_random_uuid(), id, decode(repeat('01', 32), 'hex'), now() - interval '30 days', now() + interval '1 day', now() - interval '1 day'
    FROM users WHERE email = 'c@example.org'`); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if _, err := admin.Exec(ctx, `SET ROLE grafana`); err != nil {
		t.Fatal(err)
	}

	for query, want := range map[string][]string{
		`SELECT concat_ws('|', total, active_7d) FROM identity.stats_users_total`: {
			"4|3",
		},
		`SELECT concat_ws('|', day, new_users) FROM identity.stats_users_daily ORDER BY day`: {
			"2026-12-01|2",
			"2026-12-02|2",
		},
	} {
		rows, err := admin.Query(ctx, query)
		if err != nil {
			t.Fatalf("%s: %v", query, err)
		}
		got, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			t.Fatalf("%s: %v", query, err)
		}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("%s (-want +got):\n%s", query, diff)
		}
	}
	for _, table := range []string{"users", "sessions", "email_confirmations"} {
		_, err := admin.Exec(ctx, "SELECT * FROM identity."+table)
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "42501" {
			t.Errorf("%s: %v, want 42501 (insufficient_privilege)", table, err)
		}
	}
	if _, err := admin.Exec(ctx, `RESET ROLE`); err != nil {
		t.Fatal(err)
	}

	cfg, err := pgx.ParseConfig(u.String())
	if err != nil {
		t.Fatal(err)
	}
	db := stdlib.OpenDB(*cfg)
	defer func() { _ = db.Close() }()
	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations.FS)
	if err != nil {
		t.Fatalf("goose: %v", err)
	}
	if _, err := provider.DownTo(ctx, 20261213120000); err != nil {
		t.Fatalf("down: %v", err)
	}
	var usage bool
	if err := admin.QueryRow(ctx, `SELECT has_schema_privilege('grafana', 'identity', 'USAGE')`).Scan(&usage); err != nil {
		t.Fatal(err)
	}
	if usage {
		t.Error("grafana still uses the schema after down")
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("up again: %v", err)
	}
}
