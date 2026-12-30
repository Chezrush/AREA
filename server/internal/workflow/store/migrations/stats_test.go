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

	"github.com/Chezrush/AREA/server/internal/platform/migrate"
	"github.com/Chezrush/AREA/server/internal/platform/pgtest"
	"github.com/Chezrush/AREA/server/internal/workflow/store/migrations"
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
    CREATE ROLE workflow LOGIN PASSWORD 'workflow';
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
DO $$ BEGIN
    CREATE ROLE grafana NOLOGIN;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
CREATE SCHEMA workflow AUTHORIZATION workflow;
ALTER ROLE workflow SET search_path = workflow`); err != nil {
		t.Fatalf("create the roles: %v", err)
	}
	u, err := url.Parse(adminURL)
	if err != nil {
		t.Fatal(err)
	}
	u.User = url.UserPassword("workflow", "workflow")
	if err := migrate.Up(ctx, u.String(), migrations.FS, slog.New(slog.DiscardHandler)); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	service, err := pgx.Connect(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = service.Close(ctx) }()
	if _, err := service.Exec(ctx, `
WITH w AS (
    INSERT INTO workflows (id, user_id, name, enabled)
    SELECT gen_random_uuid(), gen_random_uuid(), 'seeded', n <= 2 FROM generate_series(1, 3) AS n
    RETURNING id
)
INSERT INTO workflow_versions (id, workflow_id, version, graph)
SELECT gen_random_uuid(), id, 1, '{}' FROM w`); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if _, err := admin.Exec(ctx, `SET ROLE grafana`); err != nil {
		t.Fatal(err)
	}

	for query, want := range map[string][]string{
		`SELECT concat_ws('|', total, enabled) FROM workflow.stats_workflows_total`: {
			"3|2",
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
	for _, table := range []string{"workflows", "workflow_versions", "idempotency_keys", "template_listings"} {
		_, err := admin.Exec(ctx, "SELECT * FROM workflow."+table)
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
	if _, err := provider.DownTo(ctx, 20261214090000); err != nil {
		t.Fatalf("down: %v", err)
	}
	var usage bool
	if err := admin.QueryRow(ctx, `SELECT has_schema_privilege('grafana', 'workflow', 'USAGE')`).Scan(&usage); err != nil {
		t.Fatal(err)
	}
	if usage {
		t.Error("grafana still uses the schema after down")
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("up again: %v", err)
	}
}
