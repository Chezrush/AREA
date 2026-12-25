package migrations_test

import (
	"context"
	"errors"
	"log/slog"
	"net/url"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/Chezrush/AREA/server/internal/connector/store/migrations"
	"github.com/Chezrush/AREA/server/internal/platform/migrate"
	"github.com/Chezrush/AREA/server/internal/platform/pgtest"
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
    CREATE ROLE connector LOGIN PASSWORD 'connector';
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
DO $$ BEGIN
    CREATE ROLE grafana NOLOGIN;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
CREATE SCHEMA connector AUTHORIZATION connector;
ALTER ROLE connector SET search_path = connector`); err != nil {
		t.Fatalf("create the roles: %v", err)
	}
	u, err := url.Parse(adminURL)
	if err != nil {
		t.Fatal(err)
	}
	u.User = url.UserPassword("connector", "connector")
	if err := migrate.Up(ctx, u.String(), migrations.FS, slog.New(slog.DiscardHandler)); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	service, err := pgx.Connect(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = service.Close(ctx) }()
	if _, err := service.Exec(ctx, `
INSERT INTO connections (id, user_id, provider_id, status) VALUES
    (gen_random_uuid(), gen_random_uuid(), 'github', 'connected'),
    (gen_random_uuid(), gen_random_uuid(), 'github', 'connected'),
    (gen_random_uuid(), gen_random_uuid(), 'github', 'needs_reauth'),
    (gen_random_uuid(), gen_random_uuid(), 'google', 'connected')`); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if _, err := admin.Exec(ctx, `SET ROLE grafana`); err != nil {
		t.Fatal(err)
	}

	for query, want := range map[string][]string{
		`SELECT concat_ws('|', provider_id, status, connections) FROM connector.stats_connections ORDER BY provider_id, status`: {
			"github|connected|2",
			"github|needs_reauth|1",
			"google|connected|1",
			"google|needs_reauth|0",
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
	for _, table := range []string{"connections", "connection_tokens", "oauth_states", "executions"} {
		_, err := admin.Exec(ctx, "SELECT * FROM connector."+table)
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
	if _, err := provider.DownTo(ctx, 20261214121000); err != nil {
		t.Fatalf("down: %v", err)
	}
	var usage bool
	if err := admin.QueryRow(ctx, `SELECT has_schema_privilege('grafana', 'connector', 'USAGE')`).Scan(&usage); err != nil {
		t.Fatal(err)
	}
	if usage {
		t.Error("grafana still uses the schema after down")
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("up again: %v", err)
	}
}
