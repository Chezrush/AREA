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
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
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

// Contract § 9 and SYS-OBS: the nodes of a finished run are part of its record.
func TestStepsOfAFinishedRunCannotChange(t *testing.T) {
	ctx := context.Background()
	pool := migratedPool(t)
	id := insertRun(ctx, t, pool, "running")
	const insert = `INSERT INTO run_steps (id, run_id, node_id, status) VALUES (gen_random_uuid(), $1, $2, 'running')`
	if _, err := pool.Exec(ctx, insert, id, "a"); err != nil {
		t.Fatalf("insert while running: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE run_steps SET status = 'succeeded' WHERE run_id = $1`, id); err != nil {
		t.Fatalf("update while running: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE runs SET status = 'succeeded' WHERE id = $1`, id); err != nil {
		t.Fatalf("finish: %v", err)
	}

	for name, statement := range map[string]struct {
		sql  string
		args []any
	}{
		"insert": {insert, []any{id, "b"}},
		"update": {`UPDATE run_steps SET outputs = '{"x":1}' WHERE run_id = $1`, []any{id}},
		"delete": {`DELETE FROM run_steps WHERE run_id = $1`, []any{id}},
		"move":   {`UPDATE run_steps SET run_id = $2 WHERE run_id = $1`, []any{id, insertRunAgain(ctx, t, pool)}},
	} {
		_, err := pool.Exec(ctx, statement.sql, statement.args...)
		if got := pgCode(err); got != "23514" {
			t.Errorf("%s: code %q, want 23514 (check_violation), err %v", name, got, err)
		}
	}
}

// Who let a value through is written before the run finishes, and not after.
func TestReviewsOfAFinishedRunCannotChange(t *testing.T) {
	ctx := context.Background()
	pool := migratedPool(t)
	id := insertRun(ctx, t, pool, "suspended")
	if _, err := pool.Exec(ctx, `INSERT INTO run_steps (id, run_id, node_id) VALUES (gen_random_uuid(), $1, 'r')`, id); err != nil {
		t.Fatal(err)
	}
	const insert = `INSERT INTO reviews (id, run_id, user_id, node_id, next_node_id, status, value, on_timeout, expires_at, created_at)
VALUES (gen_random_uuid(), $1, gen_random_uuid(), 'r', 'n', $2, 'Hello', $3, now(), now())`
	for _, wrong := range [][]any{{id, "maybe", "expired"}, {id, "pending", "pending"}} {
		if _, err := pool.Exec(ctx, insert, wrong...); pgCode(err) != "23514" {
			t.Errorf("insert %v: %v, want a check violation", wrong, err)
		}
	}
	if _, err := pool.Exec(ctx, insert, id, "pending", "expired"); err != nil {
		t.Fatalf("insert: %v", err)
	}
	if _, err := pool.Exec(ctx, insert, id, "pending", "expired"); pgCode(err) != "23505" {
		t.Errorf("a second review of the node: %v, want a unique violation", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE reviews SET timed_out = true WHERE run_id = $1`, id); pgCode(err) != "23514" {
		t.Errorf("a review that waits and timed out: %v, want a check violation", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE reviews SET status = 'rejected' WHERE run_id = $1`, id); pgCode(err) != "23514" {
		t.Errorf("a decision without its date: %v, want a check violation", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE reviews SET status = 'rejected', decided_at = now(), edited_value = 'x' WHERE run_id = $1`, id); pgCode(err) != "23514" {
		t.Errorf("a refusal with a value: %v, want a check violation", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE reviews SET status = 'rejected', decided_at = now() WHERE run_id = $1`, id); err != nil {
		t.Fatalf("decide: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE runs SET status = 'rejected' WHERE id = $1`, id); err != nil {
		t.Fatalf("finish: %v", err)
	}
	for _, change := range []string{`UPDATE reviews SET status = 'approved' WHERE run_id = $1`, `DELETE FROM reviews WHERE run_id = $1`} {
		if _, err := pool.Exec(ctx, change, id); pgCode(err) != "23514" {
			t.Errorf("%s: %v, want a check violation", change, err)
		}
	}
}

// insertRunAgain adds a running run next to the ones insertRun made.
func insertRunAgain(ctx context.Context, t *testing.T, pool *pgxpool.Pool) (runID string) {
	t.Helper()
	err := pool.QueryRow(ctx, `
WITH e AS (
    INSERT INTO hook_events (id, hook_id, external_id, occurred_at)
    SELECT gen_random_uuid(), id, gen_random_uuid()::text, now() FROM hooks LIMIT 1
    RETURNING id
)
INSERT INTO runs (id, workflow_id, workflow_version_id, user_id, hook_event_id, status)
SELECT gen_random_uuid(), gen_random_uuid(), gen_random_uuid(), gen_random_uuid(), id, 'running' FROM e
RETURNING id::text`).Scan(&runID)
	if err != nil {
		t.Fatalf("insert another run: %v", err)
	}
	return runID
}

func TestGrafanaReadsTheViewsAndNoTable(t *testing.T) {
	ctx := context.Background()
	pool := pgtest.NewPool(t)
	// Roles belong to the server, which the tests of this package share.
	if _, err := pool.Exec(ctx, `CREATE ROLE grafana NOLOGIN`); err != nil && pgCode(err) != "42710" {
		t.Fatalf("role: %v", err)
	}
	if _, err := newProvider(t, pool).Up(ctx); err != nil {
		t.Fatalf("up: %v", err)
	}
	conn, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, `SET ROLE grafana`); err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = conn.Exec(ctx, `RESET ROLE`) }()

	for _, view := range []string{
		"stats_run_totals", "stats_run_duration_buckets", "stats_runs_daily",
		"stats_workflow_failures_daily", "stats_provider_daily", "stats_run_history",
	} {
		if _, err := conn.Exec(ctx, "SELECT * FROM "+view); err != nil {
			t.Errorf("%s: %v", view, err)
		}
	}
	for _, table := range []string{"runs", "run_steps", "reviews", "hooks", "hook_events", "river_job"} {
		_, err := conn.Exec(ctx, "SELECT * FROM "+table)
		if got := pgCode(err); got != "42501" {
			t.Errorf("%s: code %q, want 42501 (insufficient_privilege), err %v", table, got, err)
		}
	}
}

func TestGrafanaKeepsTheHistoryViewWithAndWithoutTheTrace(t *testing.T) {
	ctx := context.Background()
	pool := pgtest.NewPool(t)
	if _, err := pool.Exec(ctx, `CREATE ROLE grafana NOLOGIN`); err != nil && pgCode(err) != "42710" && pgCode(err) != "23505" {
		t.Fatalf("role: %v", err)
	}
	p := newProvider(t, pool)
	check := func(step string, wantColumn bool) {
		t.Helper()
		var granted, column bool
		err := pool.QueryRow(ctx, `
SELECT has_table_privilege('grafana', 'stats_run_history', 'SELECT'),
       EXISTS (SELECT FROM information_schema.columns
               WHERE table_schema = current_schema() AND table_name = 'stats_run_history' AND column_name = 'trace_id')`,
		).Scan(&granted, &column)
		if err != nil {
			t.Fatalf("%s: %v", step, err)
		}
		if !granted || column != wantColumn {
			t.Errorf("%s: granted %v, trace_id %v, want true, %v", step, granted, column, wantColumn)
		}
	}
	if _, err := p.Up(ctx); err != nil {
		t.Fatalf("up: %v", err)
	}
	check("up", true)
	if _, err := p.DownTo(ctx, 20261222100000); err != nil {
		t.Fatalf("down: %v", err)
	}
	check("down", false)
}

// The runs that failed before the dead letter store enter it.
func TestEarlierFailuresBecomeDeadLetters(t *testing.T) {
	ctx := context.Background()
	pool := pgtest.NewPool(t)
	p := newProvider(t, pool)
	if _, err := p.UpTo(ctx, 20261227115200); err != nil {
		t.Fatalf("up: %v", err)
	}
	for i, end := range []string{"failed", "succeeded"} {
		run := insertRun(ctx, t, pool, "running")
		_, err := pool.Exec(ctx, `INSERT INTO run_steps (id, run_id, node_id, status) VALUES (gen_random_uuid(), $1, 'a', 'succeeded'), (gen_random_uuid(), $1, 'b', $2)`, run, end)
		if err == nil {
			_, err = pool.Exec(ctx, `UPDATE runs SET status = $2, finished_at = now() WHERE id = $1`, run, end)
		}
		if err != nil {
			t.Fatalf("run %d: %v", i, err)
		}
	}
	if _, err := p.UpTo(ctx, 20261228090000); err != nil {
		t.Fatalf("up: %v", err)
	}
	countLetters(ctx, t, pool)
	// An earlier worker, back on this schema, fails runs without a dead letter: the next one repairs it.
	if _, err := pool.Exec(ctx, `DELETE FROM dead_letters`); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Up(ctx); err != nil {
		t.Fatalf("up: %v", err)
	}
	countLetters(ctx, t, pool)
}

// countLetters wants the one dead letter of the run that failed.
func countLetters(ctx context.Context, t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	var total, right int
	err := pool.QueryRow(ctx, `
SELECT count(*), count(*) FILTER (WHERE d.node_id = 'b' AND r.status = 'failed' AND d.user_id = r.user_id AND d.created_at = r.finished_at)
FROM dead_letters d JOIN runs r ON r.id = d.run_id`).Scan(&total, &right)
	if err != nil || total != 1 || right != 1 {
		t.Errorf("%d dead letters, %d right, %v; want one", total, right, err)
	}
}

// Going back to one run per event removes the replays, finished or not.
func TestDownRemovesTheReplays(t *testing.T) {
	ctx := context.Background()
	pool := pgtest.NewPool(t)
	p := newProvider(t, pool)
	if _, err := p.Up(ctx); err != nil {
		t.Fatalf("up: %v", err)
	}
	original := insertRun(ctx, t, pool, "failed")
	replay := `INSERT INTO runs (id, workflow_id, workflow_version_id, user_id, hook_event_id, status, replay_of, first_run_id)
SELECT gen_random_uuid(), workflow_id, workflow_version_id, user_id, hook_event_id, 'succeeded', id, id FROM runs WHERE id = $1`
	if _, err := pool.Exec(ctx, replay, original); err != nil {
		t.Fatalf("a replay on the event of its original: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO runs (id, workflow_id, workflow_version_id, user_id, hook_event_id)
SELECT gen_random_uuid(), workflow_id, workflow_version_id, user_id, hook_event_id FROM runs WHERE id = $1`, original); pgCode(err) != "23505" {
		t.Errorf("a second run on the event, not a replay: %v", err)
	}
	if _, err := p.DownTo(ctx, 20261227120000); err != nil {
		t.Fatalf("down: %v", err)
	}
	var left int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM runs`).Scan(&left); err != nil || left != 1 {
		t.Errorf("%d runs left, %v, want the original", left, err)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM runs WHERE id = $1`, original); err == nil {
		t.Error("a finished run can be deleted after the way back")
	}
}
