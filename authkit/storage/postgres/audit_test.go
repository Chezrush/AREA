package postgres_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/Chezrush/AREA/authkit/audit"
	"github.com/Chezrush/AREA/authkit/internal/pgtest"
	"github.com/Chezrush/AREA/authkit/storage/postgres"
	"github.com/Chezrush/AREA/authkit/storage/postgres/migrations"
)

type fixedClock struct{}

func (fixedClock) Now() time.Time { return now }

func entry(actor uuid.UUID, at time.Time) audit.Entry {
	return audit.Entry{OccurredAt: at, Actor: actor, Operation: "admin.users.disable", Outcome: audit.Succeeded}
}

func appendTx(ctx context.Context, pool *pgxpool.Pool, e audit.Entry) (id uuid.UUID, err error) {
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		id, err = postgres.AppendAuditTx(ctx, tx, e)
		return err
	})
	return id, err
}

func countAudit(t *testing.T, pool *pgxpool.Pool) (n int) {
	t.Helper()
	if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM audit_events").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestAuditEntryRoundTripsAndFollowsItsTransaction(t *testing.T) {
	ctx := t.Context()
	pool := pgtest.NewMigratedPool(t)
	log := audit.New(postgres.New(pool), fixedClock{})

	// No account has these identifiers: an entry does not depend on them.
	full := audit.Entry{
		OccurredAt: now.Add(-time.Hour), Actor: uuid.NewV7(), Subject: uuid.NewV7(), AssistedSession: uuid.NewV7(),
		Operation: "admin.users.disable", Target: "service:discord", Outcome: audit.Failed,
		RequestID: "req-1", Approver: uuid.NewV7(), Reason: "asked by the user",
	}
	var err error
	if full.ID, err = appendTx(ctx, pool, full); err != nil {
		t.Fatal(err)
	}
	bare, err := log.Record(ctx, audit.Entry{NoActor: true, Operation: "auth.staff_sign_in", Outcome: audit.Denied})
	if err != nil {
		t.Fatal(err)
	}
	// bare is dated now, the end of the default period: end it later.
	page, err := log.List(ctx, audit.Filter{Until: now.Add(time.Second)}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff([]audit.Entry{bare, full}, page.Entries); diff != "" {
		t.Fatalf("entries (-want +got):\n%s", diff)
	}

	rolledBack := errors.New("the change failed")
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, err := postgres.AppendAuditTx(ctx, tx, entry(uuid.NewV7(), now)); err != nil {
			return err
		}
		return rolledBack
	})
	if !errors.Is(err, rolledBack) || countAudit(t, pool) != 2 {
		t.Fatalf("err = %v, entries = %d", err, countAudit(t, pool))
	}
	if _, err := appendTx(ctx, pool, audit.Entry{}); !errors.Is(err, audit.ErrInvalid) {
		t.Fatalf("invalid: %v", err)
	}
}

func TestAuditFiltersCombineAndPagesCoverEverything(t *testing.T) {
	ctx := t.Context()
	pool := pgtest.NewMigratedPool(t)
	log := audit.New(postgres.New(pool), fixedClock{})
	actor, subject, session := uuid.NewV7(), uuid.NewV7(), uuid.NewV7()
	write := func(change func(*audit.Entry)) uuid.UUID {
		t.Helper()
		e := entry(actor, now.Add(-time.Minute))
		e.Subject, e.AssistedSession, e.Target = subject, session, "service:discord"
		change(&e)
		id, err := appendTx(ctx, pool, e)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	// Two entries of the same instant: the identifier orders them.
	first := write(func(*audit.Entry) {})
	second := write(func(*audit.Entry) {})
	for _, change := range []func(*audit.Entry){
		func(e *audit.Entry) { e.Actor = uuid.NewV7() },
		func(e *audit.Entry) { e.Subject = uuid.NewV7() },
		func(e *audit.Entry) { e.AssistedSession = uuid.Nil() },
		func(e *audit.Entry) { e.Operation = "admin.users.enable" },
		func(e *audit.Entry) { e.Target = "" },
		func(e *audit.Entry) { e.OccurredAt = now.Add(-31 * 24 * time.Hour) },
		func(e *audit.Entry) { e.OccurredAt = now }, // the end is excluded
	} {
		write(change)
	}
	filter := audit.Filter{Actor: actor, Subject: subject, AssistedSession: session, Operation: "admin.users.disable", Target: "service:discord"}
	var got []uuid.UUID
	cursor := ""
	for {
		page, err := log.List(ctx, filter, cursor, 1)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range page.Entries {
			got = append(got, e.ID)
		}
		if cursor = page.Next; cursor == "" || len(got) > 2 {
			break
		}
	}
	if !slices.Equal(got, []uuid.UUID{second, first}) {
		t.Fatalf("entries = %v, want %v then %v", got, second, first)
	}
	if page, err := log.List(ctx, audit.Filter{}, "", 100); err != nil || len(page.Entries) != 7 {
		t.Fatalf("no filter: %d entries, %v", len(page.Entries), err)
	}
}

// TestAuditEventsIsAppendOnly runs as the identity role, set up like deploy/compose/db-init.sh.
func TestAuditEventsIsAppendOnly(t *testing.T) {
	ctx := t.Context()
	adminURL := pgtest.NewURL(t)
	admin, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = admin.Close(context.Background()) }()
	// Roles belong to the whole server: they survive the other tests of this package.
	if _, err := admin.Exec(ctx, `
DO $$ BEGIN CREATE ROLE identity; EXCEPTION WHEN duplicate_object THEN NULL; END $$;
DO $$ BEGIN CREATE ROLE identity_retention NOLOGIN; EXCEPTION WHEN duplicate_object THEN NULL; END $$;
ALTER ROLE identity LOGIN PASSWORD 'identity';
GRANT identity_retention TO identity WITH INHERIT FALSE, SET TRUE;
CREATE SCHEMA identity AUTHORIZATION identity;
ALTER ROLE identity SET search_path = identity`); err != nil {
		t.Fatalf("set up the roles: %v", err)
	}
	cfg, err := pgx.ParseConfig(adminURL)
	if err != nil {
		t.Fatal(err)
	}
	cfg.User, cfg.Password = "identity", "identity"
	db := stdlib.OpenDB(*cfg)
	defer func() { _ = db.Close() }()
	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("up: %v", err)
	}
	conn, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(context.Background()) }()
	insert := `INSERT INTO audit_events (id, occurred_at, operation, outcome) VALUES (uuidv7(), now(), 'x', 'succeeded')`
	if _, err := conn.Exec(ctx, insert); err != nil {
		t.Fatalf("insert: %v", err)
	}

	refused := func(q *pgx.Conn, statement string) {
		t.Helper()
		if _, err := q.Exec(ctx, statement); pgCode(err) != "42501" {
			t.Errorf("%s: err = %v, want refused", statement, err)
		}
	}
	if _, err := admin.Exec(ctx, "SET search_path = identity"); err != nil {
		t.Fatal(err)
	}
	for _, q := range []*pgx.Conn{conn, admin} { // even a superuser
		refused(q, "UPDATE audit_events SET reason = 'x'")
		refused(q, "DELETE FROM audit_events")
		refused(q, "TRUNCATE audit_events")
	}

	if _, err := conn.Exec(ctx, "SET ROLE identity_retention"); err != nil {
		t.Fatalf("take the retention role: %v", err)
	}
	refused(conn, "UPDATE audit_events SET reason = 'x'")
	tag, err := conn.Exec(ctx, "DELETE FROM audit_events")
	if err != nil || tag.RowsAffected() != 1 {
		t.Fatalf("purge: %v, %v", tag, err)
	}
	if _, err := conn.Exec(ctx, "RESET ROLE"); err != nil {
		t.Fatal(err)
	}

	if _, err := provider.DownTo(ctx, 20261229120009); err != nil {
		t.Fatalf("down: %v", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("up again: %v", err)
	}
}

// TestAuditColumns fails when a column is added: the log stores no body and no secret.
func TestAuditColumns(t *testing.T) {
	pool := pgtest.NewMigratedPool(t)
	rows, err := pool.Query(t.Context(), `SELECT column_name::text FROM information_schema.columns
WHERE table_name = 'audit_events' ORDER BY ordinal_position`)
	if err != nil {
		t.Fatal(err)
	}
	got, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	want := "id occurred_at actor_id subject_id assisted_session_id operation target outcome request_id approver_id reason"
	if strings.Join(got, " ") != want {
		t.Fatalf("columns = %v", got)
	}
}
