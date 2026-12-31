package migrations_test

import (
	"context"
	"net/url"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/Chezrush/AREA/authkit/internal/pgtest"
	"github.com/Chezrush/AREA/authkit/storage/postgres/migrations"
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

// up applies the migrations as the role of url.
func up(ctx context.Context, t *testing.T, url string) error {
	t.Helper()
	cfg, err := pgx.ParseConfig(url)
	if err != nil {
		return err
	}
	db := stdlib.OpenDB(*cfg)
	defer func() { _ = db.Close() }()
	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations.FS)
	if err != nil {
		return err
	}
	_, err = provider.Up(ctx)
	return err
}

// TestMigrateAndDownStayInTheIdentitySchema runs the migrations as the identity role, set up like
// deploy/compose/db-init.sh does.
func TestMigrateAndDownStayInTheIdentitySchema(t *testing.T) {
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
    CREATE ROLE identity LOGIN PASSWORD 'identity';
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
CREATE SCHEMA identity AUTHORIZATION identity;
ALTER ROLE identity SET search_path = identity`); err != nil {
		t.Fatalf("create the role: %v", err)
	}
	u, err := url.Parse(adminURL)
	if err != nil {
		t.Fatal(err)
	}
	u.User = url.UserPassword("identity", "identity")

	if err := up(ctx, t, u.String()); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	want := []string{"identity.audit_events", "identity.email_confirmations", "identity.enrolment_challenges", "identity.goose_db_version", "identity.login_challenges", "identity.outbox_events", "identity.password_resets", "identity.recovery_codes", "identity.sessions", "identity.staff_roles", "identity.totp_credentials", "identity.users", "identity.webauthn_ceremonies", "identity.webauthn_credentials"}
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
	want = []string{"identity.goose_db_version"}
	if got := tables(ctx, t, admin); !slices.Equal(got, want) {
		t.Fatalf("tables after down = %v, want %v", got, want)
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("up again: %v", err)
	}
}
