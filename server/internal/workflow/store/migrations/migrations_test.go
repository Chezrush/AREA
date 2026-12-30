package migrations_test

import (
	"context"
	"log/slog"
	"net/url"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/Chezrush/AREA/server/internal/platform/migrate"
	"github.com/Chezrush/AREA/server/internal/platform/pgtest"
	"github.com/Chezrush/AREA/server/internal/workflow/store/migrations"
)

// objects lists every table and function outside the PostgreSQL catalogues, as schema.name.
func objects(ctx context.Context, t *testing.T, conn *pgx.Conn) []string {
	t.Helper()
	rows, err := conn.Query(ctx, `
SELECT schemaname || '.' || tablename FROM pg_tables
WHERE schemaname NOT IN ('pg_catalog', 'information_schema')
UNION ALL
SELECT n.nspname || '.' || p.proname || '()' FROM pg_proc p
JOIN pg_namespace n ON n.oid = p.pronamespace
WHERE n.nspname NOT IN ('pg_catalog', 'information_schema')
ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return names
}

// TestMigrateAndDownStayInTheWorkflowSchema runs the migrations as the workflow role, set up like
// deploy/compose/db-init.sh does.
func TestMigrateAndDownStayInTheWorkflowSchema(t *testing.T) {
	ctx := context.Background()
	adminURL := pgtest.NewURL(t)
	admin, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = admin.Close(ctx) }()
	// A role belongs to the whole server, not to this database: it survives a previous run.
	if _, err := admin.Exec(ctx, `
DO $$ BEGIN
    CREATE ROLE workflow LOGIN PASSWORD 'workflow';
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
CREATE SCHEMA workflow AUTHORIZATION workflow;
ALTER ROLE workflow SET search_path = workflow`); err != nil {
		t.Fatalf("create the role: %v", err)
	}
	u, err := url.Parse(adminURL)
	if err != nil {
		t.Fatal(err)
	}
	u.User = url.UserPassword("workflow", "workflow")

	if err := migrate.Up(ctx, u.String(), migrations.FS, slog.New(slog.DiscardHandler)); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	want := []string{
		"workflow.goose_db_version",
		"workflow.idempotency_keys",
		"workflow.refuse_workflow_version_change()",
		"workflow.template_listings",
		"workflow.workflow_versions",
		"workflow.workflows",
	}
	if got := objects(ctx, t, admin); !slices.Equal(got, want) {
		t.Fatalf("objects after up = %v, want %v", got, want)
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
	if _, err := provider.DownTo(ctx, 0); err != nil {
		t.Fatalf("down: %v", err)
	}
	want = []string{"workflow.goose_db_version"}
	if got := objects(ctx, t, admin); !slices.Equal(got, want) {
		t.Fatalf("objects after down = %v, want %v", got, want)
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("up again: %v", err)
	}
}
