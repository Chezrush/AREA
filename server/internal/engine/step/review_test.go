package step_test

import (
	"context"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/Chezrush/AREA/server/internal/engine/remote"
	"github.com/Chezrush/AREA/server/internal/engine/remote/remotetest"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/template"
)

func review(id, value string) remote.Node {
	return remote.Node{ID: id, Kind: remote.Review, Review: &remote.ReviewSettings{Value: value, Delay: time.Minute, OnTimeout: remote.Rejected}}
}

type reviewRow struct {
	user, node, status, value, onTimeout string
	expiresAt                            time.Time
}

func (e *env) reviews(ctx context.Context, t *testing.T, runID uuid.UUID) []reviewRow {
	t.Helper()
	rows, err := e.pool.Query(ctx, `SELECT user_id::text, node_id, status, value, on_timeout, expires_at FROM reviews WHERE run_id = $1`, runID.String())
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var found []reviewRow
	for rows.Next() {
		var r reviewRow
		if err := rows.Scan(&r.user, &r.node, &r.status, &r.value, &r.onTimeout, &r.expiresAt); err != nil {
			t.Fatal(err)
		}
		found = append(found, r)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return found
}

// waitingJobs counts the steps that a worker still has to execute.
func (e *env) waitingJobs(ctx context.Context, t *testing.T) int {
	t.Helper()
	var n int
	if err := e.pool.QueryRow(ctx, `SELECT count(*) FROM river_job WHERE kind = 'engine.step' AND state <> 'completed'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestAReviewSuspendsTheRun(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	e.connector.ExecuteFunc = func(remote.ExecuteRequest) (map[string]any, error) {
		return map[string]any{"value": "Hello"}, nil
	}
	runID := e.start(ctx, t, map[string]any{}, reaction("2", "compose", map[string]any{"text": "Hello"}),
		review("r", "{{ node_2.value }}"), reaction("4", "send_message", map[string]any{"text": "{{ node_r.value }}"}))
	e.drain(ctx, t)

	check := func(when string) {
		t.Helper()
		s := e.state(ctx, t, runID)
		if s.status != "suspended" || s.finished || s.code != "" {
			t.Errorf("%s: run = %+v", when, s)
		}
		if _, reached := s.steps["4"]; reached || len(s.steps) != 3 {
			t.Errorf("%s: steps = %+v, want none after the review", when, s.steps)
		}
		if r := s.steps["r"]; r.status != "running" || r.inputs["value"] != "Hello" || len(r.outputs) != 0 {
			t.Errorf("%s: review step = %+v", when, r)
		}
		want := reviewRow{user: e.user.String(), node: "r", status: "pending", value: "Hello", onTimeout: "rejected", expiresAt: now.Add(time.Minute)}
		got := e.reviews(ctx, t, runID)
		if len(got) != 1 || !got[0].expiresAt.Equal(want.expiresAt) {
			t.Fatalf("%s: reviews = %+v, want %+v", when, got, want)
		}
		if got[0].expiresAt = want.expiresAt; got[0] != want {
			t.Errorf("%s: review = %+v, want %+v", when, got[0], want)
		}
		if n := e.waitingJobs(ctx, t); n != 0 {
			t.Errorf("%s: %d jobs wait, want none", when, n)
		}
		if n := len(e.connector.Effects()); n != 1 {
			t.Errorf("%s: %d effects, want the one before the review", when, n)
		}
	}
	check("suspended")
	if step := e.detail(ctx, t, runID)["r"]; step.StartedAt == nil || step.FinishedAt != nil {
		t.Errorf("review step started %v, finished %v, want started only", step.StartedAt, step.FinishedAt)
	}

	// The job delivered again, as after a worker that died before it could acknowledge it.
	for _, attempt := range []int{1, 2} {
		if err := e.work(ctx, runID.String(), "r", attempt); err != nil {
			t.Fatal(err)
		}
	}
	check("delivered again")
	if n := strings.Count(e.logs.String(), "run waits for a review"); n != 1 {
		t.Errorf("the wait is logged %d times, want once", n)
	}
}

func TestAReviewWithoutItsValueFailsTheRun(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	runID := e.start(ctx, t, map[string]any{}, review("r", "{{ trigger.missing }}"), reaction("4", "send_message", nil))
	e.drain(ctx, t)
	s := e.state(ctx, t, runID)
	if s.status != "failed" || s.code != template.CodeMissingValue || s.steps["4"].skipped != "previous_failed" {
		t.Errorf("run = %+v", s)
	}
	if got := e.reviews(ctx, t, runID); len(got) != 0 {
		t.Errorf("reviews = %+v, want none", got)
	}
}

// The workflow service did not answer the first time: the run was retrying.
func TestARetriedReviewSuspendsTheRun(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	runID := e.start(ctx, t, map[string]any{"title": "Bug"}, review("r", "{{ trigger.title }}"), reaction("4", "send_message", nil))
	if err := e.work(ctx, runID.String(), "t", 1); err != nil {
		t.Fatal(err)
	}
	e.workflows.Err = remotetest.Error(apperr.ServerUnavailable)
	if err := e.work(ctx, runID.String(), "r", 1); err != nil {
		t.Fatal(err)
	}
	e.workflows.Err = nil
	if s := e.state(ctx, t, runID); s.status != "retrying" {
		t.Fatalf("run = %+v, want retrying", s)
	}
	if err := e.work(ctx, runID.String(), "r", 2); err != nil {
		t.Fatal(err)
	}
	if s := e.state(ctx, t, runID); s.status != "suspended" || s.steps["r"].code != "" {
		t.Errorf("run = %+v, want suspended", s)
	}
	if at := e.nextRetry(ctx, t, runID); at != nil {
		t.Errorf("next retry at %v, want none", at)
	}
	if got := e.reviews(ctx, t, runID); len(got) != 1 {
		t.Errorf("reviews = %+v, want one", got)
	}
}
