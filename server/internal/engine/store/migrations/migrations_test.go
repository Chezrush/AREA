package migrations_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/Chezrush/AREA/server/internal/engine/store/migrations"
	"github.com/Chezrush/AREA/server/internal/platform/pgtest"
)

func newProvider(t *testing.T, pool *pgxpool.Pool) *goose.Provider {
	t.Helper()
	db := stdlib.OpenDBFromPool(pool)
	t.Cleanup(func() { _ = db.Close() })
	p, err := goose.NewProvider(goose.DialectPostgres, db, migrations.FS)
	if err != nil {
		t.Fatalf("goose: %v", err)
	}
	return p
}

func migratedPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool := pgtest.NewPool(t)
	if _, err := newProvider(t, pool).Up(context.Background()); err != nil {
		t.Fatalf("up: %v", err)
	}
	return pool
}

func pgCode(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code
	}
	return ""
}

func TestUpDownUp(t *testing.T) {
	ctx := context.Background()
	p := newProvider(t, pgtest.NewPool(t))
	if _, err := p.Up(ctx); err != nil {
		t.Fatalf("up: %v", err)
	}
	if _, err := p.DownTo(ctx, 0); err != nil {
		t.Fatalf("down: %v", err)
	}
	if _, err := p.Up(ctx); err != nil {
		t.Fatalf("up again: %v", err)
	}
}

// insertRun creates a hook, one of its events and a run with the given status.
func insertRun(ctx context.Context, t *testing.T, pool *pgxpool.Pool, status string) (runID string) {
	t.Helper()
	err := pool.QueryRow(ctx, `
WITH h AS (
    INSERT INTO hooks (id, workflow_id, revision, user_id, workflow_version_id, trigger_node_id,
                       provider_id, trigger_id, connection_id, enabled, poll_interval, next_poll_at)
    VALUES (gen_random_uuid(), gen_random_uuid(), 1, gen_random_uuid(), gen_random_uuid(), 'trigger',
            'github', 'new_issue', gen_random_uuid(), true, interval '1 minute', now())
    RETURNING id
), e AS (
    INSERT INTO hook_events (id, hook_id, external_id, occurred_at)
    SELECT gen_random_uuid(), id, 'evt-1', now() FROM h
    RETURNING id
)
INSERT INTO runs (id, workflow_id, workflow_version_id, user_id, hook_event_id, status)
SELECT gen_random_uuid(), gen_random_uuid(), gen_random_uuid(), gen_random_uuid(), id, $1 FROM e
RETURNING id::text`, status).Scan(&runID)
	if err != nil {
		t.Fatalf("insert run: %v", err)
	}
	return runID
}

func TestHookEventIsUnique(t *testing.T) {
	ctx := context.Background()
	pool := migratedPool(t)
	insertRun(ctx, t, pool, "queued")

	_, err := pool.Exec(ctx, `
INSERT INTO hook_events (id, hook_id, external_id, occurred_at)
SELECT gen_random_uuid(), id, 'evt-1', now() FROM hooks`)
	if got := pgCode(err); got != "23505" {
		t.Fatalf("second insert: code %q, want 23505 (unique_violation), err %v", got, err)
	}
}

func TestRunStatusIsChecked(t *testing.T) {
	ctx := context.Background()
	pool := migratedPool(t)
	id := insertRun(ctx, t, pool, "queued")

	_, err := pool.Exec(ctx, `UPDATE runs SET status = 'done' WHERE id = $1`, id)
	if got := pgCode(err); got != "23514" {
		t.Fatalf("unknown status: code %q, want 23514 (check_violation), err %v", got, err)
	}
}

func TestFinishedRunIsImmutable(t *testing.T) {
	for _, status := range []string{"succeeded", "failed", "rejected", "expired"} {
		t.Run(status, func(t *testing.T) {
			pool := migratedPool(t)
			ctx := context.Background()
			id := insertRun(ctx, t, pool, status)

			_, err := pool.Exec(ctx, `UPDATE runs SET error_code = 'x' WHERE id = $1`, id)
			if got := pgCode(err); got != "23514" {
				t.Errorf("update: code %q, want 23514, err %v", got, err)
			}
			_, err = pool.Exec(ctx, `DELETE FROM runs WHERE id = $1`, id)
			if got := pgCode(err); got != "23514" {
				t.Errorf("delete: code %q, want 23514, err %v", got, err)
			}
		})
	}
}

func TestUnfinishedRunCanChange(t *testing.T) {
	ctx := context.Background()
	pool := migratedPool(t)
	id := insertRun(ctx, t, pool, "running")

	tag, err := pool.Exec(ctx, `UPDATE runs SET status = 'succeeded', finished_at = now() WHERE id = $1`, id)
	if err != nil || tag.RowsAffected() != 1 {
		t.Fatalf("finish a running run: rows %d, err %v", tag.RowsAffected(), err)
	}

	other := insertRun(ctx, t, pool, "queued")
	tag, err = pool.Exec(ctx, `DELETE FROM runs WHERE id = $1`, other)
	if err != nil || tag.RowsAffected() != 1 {
		t.Fatalf("delete a queued run: rows %d, err %v", tag.RowsAffected(), err)
	}
}
