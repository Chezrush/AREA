package step_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"uuid"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Chezrush/AREA/server/internal/engine/ingest"
	"github.com/Chezrush/AREA/server/internal/engine/remote"
	"github.com/Chezrush/AREA/server/internal/engine/remote/remotetest"
	"github.com/Chezrush/AREA/server/internal/engine/runs"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
	"github.com/Chezrush/AREA/server/internal/platform/pgtest"
	"github.com/Chezrush/AREA/server/internal/platform/queue"
)

// rows dumps what the database holds of one run.
func (e *env) rows(ctx context.Context, t *testing.T, run uuid.UUID) string {
	t.Helper()
	var dump string
	err := e.pool.QueryRow(ctx, `
SELECT (SELECT row_to_json(r)::text FROM runs r WHERE id = $1) ||
       (SELECT string_agg(row_to_json(s)::text, ' ' ORDER BY node_id) FROM run_steps s WHERE run_id = $1)`, run.String()).Scan(&dump)
	if err != nil {
		t.Fatal(err)
	}
	return dump
}

func (e *env) replay(ctx context.Context, t *testing.T, run uuid.UUID, key string) uuid.UUID {
	t.Helper()
	id, err := e.ingest.Replay(ctx, ingest.Replay{UserID: e.user, RunID: run, Key: key})
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	return id
}

// failing makes the reaction pin_message fail until the returned function is called.
func (e *env) failing() (repair func()) {
	broken := true
	e.connector.ExecuteFunc = func(req remote.ExecuteRequest) (map[string]any, error) {
		if broken && req.ReactionID == "pin_message" {
			return nil, remotetest.Error(apperr.ConnectionNeedsReauth)
		}
		return map[string]any{"message_id": "m-1"}, nil
	}
	return func() { broken = false }
}

// calls lists "reaction key" for each call to connector.
func (e *env) calls() []string {
	var calls []string
	for _, c := range e.connector.Effects() {
		calls = append(calls, c.ReactionID+" "+c.IdempotencyKey)
	}
	return calls
}

func TestAReplayStartsAtTheFailedNode(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	repair := e.failing()
	original := e.start(ctx, t, map[string]any{"title": "Bug"},
		reaction("a", "send_message", map[string]any{"text": "{{ trigger.title }}"}),
		reaction("b", "pin_message", map[string]any{"message": "{{ node_a.message_id }}"}),
		reaction("c", "send_message", map[string]any{"text": "done"}),
	)
	e.drain(ctx, t)
	before := e.rows(ctx, t, original)

	// The cause is still there: the replay fails too, and is itself replayed.
	second := e.replay(ctx, t, original, "")
	e.drain(ctx, t)
	if s := e.state(ctx, t, second); s.status != "failed" || s.steps["c"].skipped != "previous_failed" {
		t.Fatalf("replay with the cause still there = %+v", s)
	}
	repair()
	third := e.replay(ctx, t, second, "")
	e.drain(ctx, t)

	s := e.state(ctx, t, third)
	if s.status != "succeeded" || s.steps["b"].inputs["message"] != "m-1" || s.steps["c"].status != "succeeded" {
		t.Fatalf("replay once repaired = %+v", s)
	}
	key := original.String()
	want := []string{"send_message " + key + ":a", "pin_message " + key + ":b", "pin_message " + key + ":b", "pin_message " + key + ":b", "send_message " + key + ":c"}
	if diff := cmp.Diff(want, e.calls()); diff != "" {
		t.Errorf("calls to connector (-want +got):\n%s", diff)
	}
	if after := e.rows(ctx, t, original); after != before {
		t.Errorf("the original changed:\n%s\n%s", before, after)
	}

	store := runs.New(e.pool, clock.System{})
	got, err := store.Get(ctx, e.user, third)
	if err != nil {
		t.Fatal(err)
	}
	reused := map[string]bool{}
	for _, st := range got.Steps {
		reused[st.NodeID] = st.Reused
	}
	if got.ReplayOf == nil || *got.ReplayOf != second || got.TriggerOutputs["title"] != "Bug" {
		t.Errorf("run = %+v", got)
	}
	if diff := cmp.Diff(map[string]bool{"t": true, "a": true, "b": false, "c": false}, reused); diff != "" {
		t.Errorf("reused steps (-want +got):\n%s", diff)
	}
	if got.ReplayRunID != nil {
		t.Errorf("the last run is replayed by %s", got.ReplayRunID)
	}
	if first, err := store.Get(ctx, e.user, original); err != nil || first.ReplayOf != nil || first.ReplayRunID == nil || *first.ReplayRunID != second {
		t.Errorf("original = %+v, %v", first, err)
	}

	// Each failure left a dead letter, now closed, and counts once.
	yes, no := true, false
	if open, _, err := store.DeadLetters(ctx, e.user, 10, "", &no); err != nil || len(open) != 0 {
		t.Errorf("open dead letters = %+v, %v", open, err)
	}
	closed, _, err := store.DeadLetters(ctx, e.user, 10, "", &yes)
	if err != nil || len(closed) != 2 {
		t.Fatalf("closed dead letters = %+v, %v", closed, err)
	}
	replays := map[uuid.UUID]uuid.UUID{}
	for _, letter := range closed {
		if letter.ReplayRunID == nil || letter.ReplayedAt == nil {
			t.Fatalf("closed dead letter = %+v", letter)
		}
		replays[letter.RunID] = *letter.ReplayRunID
	}
	if diff := cmp.Diff(map[uuid.UUID]uuid.UUID{original: second, second: third}, replays); diff != "" {
		t.Errorf("replays (-want +got):\n%s", diff)
	}
	failed, _ := e.counted(ctx, t, "failed")
	succeeded, _ := e.counted(ctx, t, "succeeded")
	if failed != 2 || succeeded != 1 {
		t.Errorf("%d failed and %d succeeded runs counted, want 2 and 1", failed, succeeded)
	}
	// Three calls of b, one of a and one of c.
	var counted int
	if err := e.pool.QueryRow(ctx, `SELECT sum(total) FROM stats_provider_daily WHERE role = 'reaction'`).Scan(&counted); err != nil || counted != 5 {
		t.Errorf("%d reactions counted, %v, want 5", counted, err)
	}
}

func TestAReplayKeepsTheBranchTaken(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	repair := e.failing()
	bug := "bug"
	original := e.startGraph(ctx, t, map[string]any{"title": "a bug"}, []remote.Node{
		{ID: "c", Kind: remote.Condition, Test: &remote.Test{Value: "{{ trigger.title }}", Operator: remote.Contains, CompareTo: &bug}},
		reaction("yes", "pin_message", map[string]any{}),
		reaction("no", "send_message", map[string]any{}),
	}, []remote.Edge{
		{From: "t", To: "c", Branch: remote.Next}, {From: "c", To: "yes", Branch: remote.True}, {From: "c", To: "no", Branch: remote.False},
	})
	e.drain(ctx, t)
	repair()
	replay := e.replay(ctx, t, original, "")
	e.drain(ctx, t)
	s := e.state(ctx, t, replay)
	if s.status != "succeeded" || s.steps["yes"].status != "succeeded" || s.steps["no"].skipped != "branch_not_taken" || s.steps["c"].status != "succeeded" {
		t.Errorf("replay = %+v", s)
	}
}

func TestARunIsReplayedOnce(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	e.failing()
	run := e.start(ctx, t, map[string]any{}, reaction("b", "pin_message", map[string]any{}))
	ask := ingest.Replay{UserID: e.user, RunID: run, Key: "click"}
	if _, err := e.ingest.Replay(ctx, ask); !errors.Is(err, ingest.ErrNotReplayable) {
		t.Errorf("a run that has not finished: %v", err)
	}
	e.drain(ctx, t)
	if _, err := e.ingest.Replay(ctx, ingest.Replay{UserID: uuid.NewV7(), RunID: run}); !errors.Is(err, ingest.ErrRunNotFound) {
		t.Errorf("another user: %v", err)
	}

	// The same click eight times at once: every request gets the same run.
	ids, errs := e.replayTogether(ctx, t, ask)
	if err := errors.Join(errs...); err != nil || slices.ContainsFunc(ids, func(id uuid.UUID) bool { return id != ids[0] }) {
		t.Errorf("one key: runs %v, errors %v", ids, err)
	}
	for _, key := range []string{"", "another"} {
		if _, err := e.ingest.Replay(ctx, ingest.Replay{UserID: e.user, RunID: run, Key: key}); !errors.Is(err, ingest.ErrAlreadyReplayed) {
			t.Errorf("replayed again with the key %q: %v", key, err)
		}
	}
	var stored int
	if err := e.pool.QueryRow(ctx, `SELECT count(*) FROM runs`).Scan(&stored); err != nil || stored != 2 {
		t.Errorf("%d runs, %v, want the original and one replay", stored, err)
	}
}

// replayTogether sends the same request eight times at once.
func (e *env) replayTogether(ctx context.Context, t *testing.T, ask ingest.Replay) ([]uuid.UUID, []error) {
	t.Helper()
	ids, errs := make([]uuid.UUID, 8), make([]error, 8)
	pgtest.Together(ctx, t, e.pool, len(ids), func(pool *pgxpool.Pool, i int) {
		ids[i], errs[i] = ingest.New(pool, e.queue).Replay(ctx, ask)
	})
	return ids, errs
}

// Without a key, one request replays the run and the others are told so, not
// that the database refused them.
func TestRequestsWithoutAKeyReplayARunOnce(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	e.failing()
	run := e.start(ctx, t, map[string]any{}, reaction("b", "pin_message", map[string]any{}))
	e.drain(ctx, t)
	_, errs := e.replayTogether(ctx, t, ingest.Replay{UserID: e.user, RunID: run})
	replayed, refused := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
			replayed++
		case errors.Is(err, ingest.ErrAlreadyReplayed):
			refused++
		}
	}
	if replayed != 1 || refused != 7 {
		t.Errorf("%d replays and %d refusals, want 1 and 7: %v", replayed, refused, errors.Join(errs...))
	}
}

// A worker of an earlier version ends a run without writing its dead letter.
func TestAFailedRunWithoutItsDeadLetterIsReplayed(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	e.failing()
	run := e.start(ctx, t, map[string]any{}, reaction("b", "pin_message", map[string]any{}))
	e.drain(ctx, t)
	if _, err := e.pool.Exec(ctx, `DELETE FROM dead_letters`); err != nil {
		t.Fatal(err)
	}
	if _, err := e.ingest.Replay(ctx, ingest.Replay{UserID: uuid.NewV7(), RunID: run}); !errors.Is(err, ingest.ErrRunNotFound) {
		t.Errorf("another user: %v", err)
	}
	_, errs := e.replayTogether(ctx, t, ingest.Replay{UserID: e.user, RunID: run, Key: "click"})
	if err := errors.Join(errs...); err != nil {
		t.Fatal(err)
	}
	letters, _, err := runs.New(e.pool, clock.System{}).DeadLetters(ctx, e.user, 10, "", nil)
	if err != nil || len(letters) != 1 || letters[0].RunID != run || letters[0].NodeID != "b" || letters[0].ReplayRunID == nil {
		t.Errorf("dead letters = %+v, %v", letters, err)
	}
}

// The account of a user goes with every run (SEC-GDPR), here oldest first.
func TestAReplayedChainCanBeDeleted(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	e.failing()
	chain := []uuid.UUID{e.start(ctx, t, map[string]any{}, reaction("b", "pin_message", map[string]any{}))}
	e.drain(ctx, t)
	for range 2 {
		chain = append(chain, e.replay(ctx, t, chain[len(chain)-1], ""))
		e.drain(ctx, t)
	}
	// Finished runs are immutable: only the owner of the tables can lift that.
	remove := func(ids []uuid.UUID) error {
		return pgx.BeginFunc(ctx, e.pool, func(tx pgx.Tx) error {
			lift := func(verb string) error {
				for table, trigger := range map[string]string{
					"runs": "trg_runs_refuse_finished_change", "run_steps": "trg_run_steps_refuse_finished_run",
					"run_step_attempts": "trg_run_step_attempts_refuse_finished_run",
				} {
					if _, err := tx.Exec(ctx, "ALTER TABLE "+table+" "+verb+" TRIGGER "+trigger); err != nil {
						return err
					}
				}
				return nil
			}
			if err := lift("DISABLE"); err != nil {
				return err
			}
			for _, id := range ids {
				if _, err := tx.Exec(ctx, `DELETE FROM runs WHERE id = $1`, id.String()); err != nil {
					return err
				}
			}
			if _, err := tx.Exec(ctx, `SET CONSTRAINTS ALL IMMEDIATE`); err != nil {
				return err
			}
			return lift("ENABLE")
		})
	}
	if err := remove(chain[:1]); err == nil {
		t.Error("the original was deleted under its replays")
	}
	if err := remove(chain); err != nil {
		t.Fatalf("delete the chain: %v", err)
	}
	var left int
	err := e.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM runs) + (SELECT count(*) FROM run_steps) + (SELECT count(*) FROM dead_letters)`).Scan(&left)
	if err != nil || left != 0 {
		t.Errorf("%d rows left, %v", left, err)
	}
}

type brokenQueue struct{}

func (brokenQueue) EnqueueTx(context.Context, pgx.Tx, queue.JobArgs, queue.InsertOpts) error {
	return errors.New("queue down")
}

func TestAReplayThatCannotBeQueuedLeavesNothing(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	e.failing()
	run := e.start(ctx, t, map[string]any{}, reaction("b", "pin_message", map[string]any{}))
	e.drain(ctx, t)
	if _, err := ingest.New(e.pool, brokenQueue{}).Replay(ctx, ingest.Replay{UserID: e.user, RunID: run}); err == nil {
		t.Fatal("no error")
	}
	// The dead letter is still open.
	e.replay(ctx, t, run, "")
	var stored int
	if err := e.pool.QueryRow(ctx, `SELECT count(*) FROM runs`).Scan(&stored); err != nil || stored != 2 {
		t.Errorf("%d runs, %v, want two", stored, err)
	}
}

func TestASucceededRunIsNotReplayed(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	run := e.start(ctx, t, map[string]any{}, reaction("a", "send_message", map[string]any{}))
	e.drain(ctx, t)
	if _, err := e.ingest.Replay(ctx, ingest.Replay{UserID: e.user, RunID: run}); !errors.Is(err, ingest.ErrNotReplayable) {
		t.Errorf("replay = %v", err)
	}
}
