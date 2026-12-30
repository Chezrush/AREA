package step_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"uuid"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5"

	"github.com/Chezrush/AREA/server/internal/engine/ingest"
	"github.com/Chezrush/AREA/server/internal/engine/remote"
	"github.com/Chezrush/AREA/server/internal/engine/remote/remotetest"
	"github.com/Chezrush/AREA/server/internal/engine/runs"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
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
	if first, err := store.Get(ctx, e.user, original); err != nil || first.ReplayOf != nil {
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

	// A double click: both requests get the same run.
	ids, errs := make([]uuid.UUID, 2), make([]error, 2)
	var both sync.WaitGroup
	for i := range ids {
		both.Go(func() { ids[i], errs[i] = e.ingest.Replay(ctx, ask) })
	}
	both.Wait()
	if errors.Join(errs...) != nil || ids[0] != ids[1] {
		t.Errorf("double click: runs %v, errors %v", ids, errs)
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
