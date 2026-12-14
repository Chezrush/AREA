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

	"github.com/Chezrush/AREA/server/internal/connector/store/migrations"
	"github.com/Chezrush/AREA/server/internal/platform/migrate"
	"github.com/Chezrush/AREA/server/internal/platform/pgtest"
)

// tables lists every table outside the PostgreSQL catalogues, as schema.table.
func tables(ctx context.Context, t *testing.T, conn *pgx.Conn) []string {
	t.Helper()
	rows, err := conn.Query(ctx, `
SELECT schemaname || '.' || tablename FROM pg_tables
WHERE schemaname NOT IN ('pg_catalog', 'information_schema')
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

// TestMigrateAndDownStayInTheConnectorSchema runs the migrations as the connector role, set up like
// deploy/compose/db-init.sh does.
func TestMigrateAndDownStayInTheConnectorSchema(t *testing.T) {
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
    CREATE ROLE connector LOGIN PASSWORD 'connector';
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
CREATE SCHEMA connector AUTHORIZATION connector;
ALTER ROLE connector SET search_path = connector`); err != nil {
		t.Fatalf("create the role: %v", err)
	}
	u, err := url.Parse(adminURL)
	if err != nil {
		t.Fatal(err)
	}
	u.User = url.UserPassword("connector", "connector")

	if err := migrate.Up(ctx, u.String(), migrations.FS, slog.New(slog.DiscardHandler)); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	want := []string{"connector.connection_tokens", "connector.connections", "connector.executions", "connector.goose_db_version", "connector.oauth_states"}
	if got := tables(ctx, t, admin); !slices.Equal(got, want) {
		t.Fatalf("tables after up = %v, want %v", got, want)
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
	want = []string{"connector.goose_db_version"}
	if got := tables(ctx, t, admin); !slices.Equal(got, want) {
		t.Fatalf("tables after down = %v, want %v", got, want)
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("up again: %v", err)
	}
}
