package step_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel/trace"

	"github.com/Chezrush/AREA/server/internal/engine/condition"
	"github.com/Chezrush/AREA/server/internal/engine/ingest"
	"github.com/Chezrush/AREA/server/internal/engine/jobs"
	"github.com/Chezrush/AREA/server/internal/engine/remote"
	"github.com/Chezrush/AREA/server/internal/engine/remote/remotetest"
	"github.com/Chezrush/AREA/server/internal/engine/step"
	"github.com/Chezrush/AREA/server/internal/engine/store/storetest"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
	"github.com/Chezrush/AREA/server/internal/platform/queue"
	"github.com/Chezrush/AREA/server/internal/platform/queue/riverq"
	"github.com/Chezrush/AREA/server/internal/platform/template"
)

const maxAttempts = 3

// retry waits 10s, then 15s (20s capped), between the three attempts.
var retry = step.Retry{MaxAttempts: maxAttempts, Delay: 10 * time.Second, Factor: 2, MaxDelay: 15 * time.Second}

var now = time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)

type env struct {
	pool      *pgxpool.Pool
	queue     queue.Enqueuer
	ingest    *ingest.Ingest
	connector *remotetest.Connector
	workflows *remotetest.Workflows
	worker    *step.Worker
	user      uuid.UUID
	logs      *bytes.Buffer
	logger    *slog.Logger // writes to logs, from several goroutines at once
}

// counted is what the run aggregates say of the runs of one final status.
func (e *env) counted(ctx context.Context, t *testing.T, status string) (runs int, seconds float64) {
	t.Helper()
	err := e.pool.QueryRow(ctx, `SELECT runs, duration_sum_seconds FROM stats_run_totals WHERE status = $1`, status).Scan(&runs, &seconds)
	if err != nil {
		t.Fatalf("run totals: %v", err)
	}
	return runs, seconds
}

func newEnv(t *testing.T) *env {
	t.Helper()
	pool := storetest.NewPool(t)
	q, err := riverq.New(pool, queue.Config{Concurrency: 1, DefaultMaxAttempts: maxAttempts}, nil)
	if err != nil {
		t.Fatal(err)
	}
	e := &env{pool: pool, queue: q, ingest: ingest.New(pool, q), connector: &remotetest.Connector{}, workflows: &remotetest.Workflows{}, user: uuid.NewV7(), logs: &bytes.Buffer{}}
	e.logger = slog.New(slog.NewTextHandler(e.logs, nil))
	e.worker = step.New(pool, q, e.connector, e.workflows, retry, clock.NewFake(now), e.logger)
	return e
}

func reaction(id, component string, params map[string]any) remote.Node {
	return remote.Node{ID: id, Kind: remote.Reaction, ProviderID: "discord", ComponentID: component, Params: params}
}

// start stores a version made of a trigger then nodes in a line, and one
// event with trigger outputs; it returns the new run.
func (e *env) start(ctx context.Context, t *testing.T, trigger map[string]any, nodes ...remote.Node) uuid.UUID {
	t.Helper()
	var edges []remote.Edge
	prev := "t"
	for _, n := range nodes {
		edges = append(edges, remote.Edge{From: prev, To: n.ID, Branch: remote.Next})
		prev = n.ID
	}
	return e.startGraph(ctx, t, trigger, nodes, edges)
}

// startGraph is start with the edges given: the trigger is node "t".
func (e *env) startGraph(ctx context.Context, t *testing.T, trigger map[string]any, nodes []remote.Node, edges []remote.Edge) uuid.UUID {
	t.Helper()
	v := remote.Version{
		ID: uuid.NewV7(), WorkflowID: uuid.NewV7(), Number: 1,
		Nodes: append([]remote.Node{{ID: "t", Kind: remote.Trigger, ProviderID: "github", ComponentID: "new_issue"}}, nodes...),
		Edges: edges,
	}
	e.workflows.Add(e.user, v)

	hookID := uuid.NewV7()
	_, err := e.pool.Exec(ctx, `
INSERT INTO hooks (id, workflow_id, revision, user_id, workflow_version_id, trigger_node_id,
                   provider_id, trigger_id, params, enabled, poll_interval, next_poll_at)
VALUES ($1, $2, 1, $3, $4, 't', 'github', 'new_issue', '{}', true, interval '1 minute', now())`,
		hookID.String(), v.WorkflowID.String(), e.user.String(), v.ID.String())
	if err != nil {
		t.Fatal(err)
	}
	res, err := e.ingest.Record(ctx, hookID, []ingest.Event{{ExternalID: "1", OccurredAt: now, Outputs: trigger}})
	if err != nil {
		t.Fatal(err)
	}
	return res[0].RunID
}

// drain works the queued step jobs in order, as a worker would, until none is left.
func (e *env) drain(ctx context.Context, t *testing.T) {
	t.Helper()
	for range 20 {
		var id int64
		var raw []byte
		err := e.pool.QueryRow(ctx, `SELECT id, args FROM river_job WHERE kind = 'engine.step' AND state = 'available' ORDER BY id LIMIT 1`).Scan(&id, &raw)
		if errors.Is(err, pgx.ErrNoRows) {
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		var args jobs.StepArgs
		if err := json.Unmarshal(raw, &args); err != nil {
			t.Fatal(err)
		}
		if err := e.work(ctx, args.RunID, args.NodeID, 1); err != nil {
			t.Fatalf("step %s: %v", args.NodeID, err)
		}
		if _, err := e.pool.Exec(ctx, `UPDATE river_job SET state = 'completed', finalized_at = now() WHERE id = $1`, id); err != nil {
			t.Fatal(err)
		}
	}
	t.Fatal("steps never ran out")
}

func (e *env) work(ctx context.Context, runID, nodeID string, attempt int) error {
	return e.worker.Work(ctx, &queue.Job[jobs.StepArgs]{Attempt: 1, MaxAttempts: 5, Args: jobs.StepArgs{RunID: runID, NodeID: nodeID, Attempt: attempt}})
}

func (e *env) nextRetry(ctx context.Context, t *testing.T, runID uuid.UUID) *time.Time {
	t.Helper()
	var at *time.Time
	if err := e.pool.QueryRow(ctx, `SELECT next_retry_at FROM runs WHERE id = $1`, runID.String()).Scan(&at); err != nil {
		t.Fatal(err)
	}
	return at
}

type runState struct {
	status   string
	code     string
	finished bool
	steps    map[string]stepState
}

type stepState struct {
	status  string
	skipped string
	code    string
	inputs  map[string]any
	outputs map[string]any
}

func (e *env) state(ctx context.Context, t *testing.T, runID uuid.UUID) runState {
	t.Helper()
	var s runState
	var code *string
	var finishedAt *time.Time
	err := e.pool.QueryRow(ctx, `SELECT status, error_code, finished_at FROM runs WHERE id = $1`, runID.String()).Scan(&s.status, &code, &finishedAt)
	if err != nil {
		t.Fatal(err)
	}
	if code != nil {
		s.code = *code
	}
	s.finished = finishedAt != nil
	rows, err := e.pool.Query(ctx, `SELECT node_id, status, error_code, COALESCE(skipped_reason, ''), inputs, outputs FROM run_steps WHERE run_id = $1`, runID.String())
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	s.steps = map[string]stepState{}
	for rows.Next() {
		var node string
		var st stepState
		var stepCode *string
		var in, out []byte
		if err := rows.Scan(&node, &st.status, &stepCode, &st.skipped, &in, &out); err != nil {
			t.Fatal(err)
		}
		if stepCode != nil {
			st.code = *stepCode
		}
		if err := json.Unmarshal(in, &st.inputs); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(out, &st.outputs); err != nil {
			t.Fatal(err)
		}
		s.steps[node] = st
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestTriggerAndTwoReactionsSucceed(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	e.connector.ExecuteFunc = func(req remote.ExecuteRequest) (map[string]any, error) {
		return map[string]any{"message_id": "m-" + req.ReactionID}, nil
	}
	runID := e.start(ctx, t, map[string]any{"title": "Bug", "number": 7.0},
		reaction("a", "send_message", map[string]any{"text": "New issue: {{ trigger.title }} #{{ trigger.number }}", "silent": true}),
		reaction("b", "pin_message", map[string]any{"message": "{{ node_a.message_id }}", "tags": []any{"{{ trigger.title }}"}}),
	)

	e.drain(ctx, t)

	s := e.state(ctx, t, runID)
	if s.status != "succeeded" || s.code != "" || !s.finished || len(s.steps) != 3 {
		t.Fatalf("run = %+v", s)
	}
	for id, st := range s.steps {
		if st.status != "succeeded" {
			t.Errorf("step %s = %+v", id, st)
		}
	}
	if got := s.steps["t"].outputs["title"]; got != "Bug" {
		t.Errorf("trigger step outputs = %v", s.steps["t"].outputs)
	}
	if got := s.steps["a"].outputs["message_id"]; got != "m-send_message" {
		t.Errorf("outputs of a = %v", s.steps["a"].outputs)
	}
	if got := s.steps["b"].outputs["message_id"]; got != "m-pin_message" {
		t.Errorf("outputs of b = %v", s.steps["b"].outputs)
	}

	effects := e.connector.Effects()
	if len(effects) != 2 {
		t.Fatalf("%d effects, want 2", len(effects))
	}
	a, b := effects[0], effects[1]
	if a.Params["text"] != "New issue: Bug #7" || a.Params["silent"] != any(true) || a.IdempotencyKey != runID.String()+":a" || a.UserID != e.user {
		t.Errorf("first effect = %+v", a)
	}
	if b.Params["message"] != "m-send_message" || b.Params["tags"].([]any)[0] != "Bug" || b.IdempotencyKey != runID.String()+":b" {
		t.Errorf("second effect = %+v", b)
	}
	if s.steps["a"].inputs["text"] != "New issue: Bug #7" {
		t.Errorf("inputs of a = %v", s.steps["a"].inputs)
	}
}

func TestSameStepTwiceHasOneEffect(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	runID := e.start(ctx, t, map[string]any{"title": "Bug"}, reaction("a", "send_message", map[string]any{"text": "{{ trigger.title }}"}))
	e.drain(ctx, t)

	// Delivered again after it finished: nothing to do.
	if err := e.work(ctx, runID.String(), "a", 1); err != nil {
		t.Fatal(err)
	}
	// The step result was lost, as when a worker dies before its commit: the
	// key makes connector answer with the stored outputs.
	if _, err := e.pool.Exec(ctx, `ALTER TABLE runs DISABLE TRIGGER trg_runs_refuse_finished_change;
UPDATE runs SET status = 'running', finished_at = NULL WHERE id = '`+runID.String()+`';
DELETE FROM run_steps WHERE node_id = 'a';
ALTER TABLE runs ENABLE TRIGGER trg_runs_refuse_finished_change`); err != nil {
		t.Fatal(err)
	}
	if err := e.work(ctx, runID.String(), "a", 2); err != nil {
		t.Fatal(err)
	}
	if n := len(e.connector.Effects()); n != 1 {
		t.Fatalf("%d effects, want 1", n)
	}
	if s := e.state(ctx, t, runID); s.status != "succeeded" || s.steps["a"].status != "succeeded" {
		t.Fatalf("run = %+v", s)
	}
}

// A run counts once, with its status and the time since it was created, when
// its end is committed; a step delivered again does not count it twice.
func TestEndedRunsAreCountedOnce(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	ok := e.start(ctx, t, map[string]any{"title": "Bug"}, reaction("a", "send_message", map[string]any{"text": "{{ trigger.title }}"}))
	failed := e.start(ctx, t, map[string]any{"title": "Bug"}, reaction("b", "send_message", map[string]any{"text": "{{ trigger.nope }}"}))
	if _, err := e.pool.Exec(ctx, `UPDATE runs SET created_at = $1`, now.Add(-90*time.Second)); err != nil {
		t.Fatal(err)
	}
	e.drain(ctx, t)
	if err := e.work(ctx, ok.String(), "a", 1); err != nil {
		t.Fatal(err)
	}
	if err := e.work(ctx, failed.String(), "b", 1); err != nil {
		t.Fatal(err)
	}

	for _, status := range []string{"succeeded", "failed"} {
		if runs, seconds := e.counted(ctx, t, status); runs != 1 || seconds != 90 {
			t.Fatalf("%s: %d runs, %v s, want one run of 90 s", status, runs, seconds)
		}
	}
}

func TestAFinishedRunIsLoggedOnce(t *testing.T) {
	sc := trace.NewSpanContext(trace.SpanContextConfig{TraceID: trace.TraceID{0x0a}, SpanID: trace.SpanID{0x0b}})
	for status, text := range map[string]string{"succeeded": "{{ trigger.title }}", "failed": "{{ trigger.nope }}"} {
		t.Run(status, func(t *testing.T) {
			e := newEnv(t)
			ctx := trace.ContextWithSpanContext(context.Background(), sc)
			runID := e.start(ctx, t, map[string]any{"title": "Bug"}, reaction("a", "send_message", map[string]any{"text": text}))
			if _, err := e.pool.Exec(ctx, `UPDATE runs SET created_at = $1`, now.Add(-90*time.Second)); err != nil {
				t.Fatal(err)
			}
			e.drain(ctx, t)
			// Delivered again after the end: nothing more to say.
			if err := e.work(ctx, runID.String(), "a", 1); err != nil {
				t.Fatal(err)
			}

			logs := e.logs.String()
			if n := strings.Count(logs, `msg="run finished"`); n != 1 {
				t.Fatalf("%d lines, want 1:\n%s", n, logs)
			}
			want := `msg="run finished" run_id=` + runID.String() + ` status=` + status +
				` duration=1m30s trace_id=0a000000000000000000000000000000`
			if !strings.Contains(logs, want) {
				t.Errorf("logs miss %q:\n%s", want, logs)
			}
		})
	}
}

func TestFinalFailures(t *testing.T) {
	tests := []struct {
		name    string
		params  map[string]any
		execErr error
		code    string
	}{
		{"missing value", map[string]any{"text": "{{ trigger.nope }}"}, nil, "template.missing_value"},
		{"value too large", map[string]any{"text": strings.Repeat("{{ trigger.title }}", template.MaxBytes)}, nil, "template.too_large"},
		{"permanent connector error", map[string]any{"text": "hi"}, remotetest.Error(apperr.ConnectionNeedsReauth), "connection.needs_reauth"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			e := newEnv(t)
			e.connector.ExecuteFunc = func(remote.ExecuteRequest) (map[string]any, error) { return nil, tt.execErr }
			runID := e.start(ctx, t, map[string]any{"title": "Bug"},
				reaction("a", "send_message", tt.params),
				reaction("b", "pin_message", map[string]any{}),
			)
			e.drain(ctx, t)

			s := e.state(ctx, t, runID)
			if s.status != "failed" || s.code != tt.code || !s.finished {
				t.Fatalf("run = %+v, want failed with %s", s, tt.code)
			}
			if a := s.steps["a"]; a.status != "failed" || a.code != tt.code {
				t.Fatalf("step a = %+v", a)
			}
			if b := s.steps["b"]; b.status != "skipped" || b.skipped != "previous_failed" {
				t.Fatalf("step b = %+v, want it skipped after a failed", b)
			}
			if sent := e.connector.Effects(); len(sent) > 1 || (len(sent) == 1 && sent[0].ReactionID != "send_message") {
				t.Fatalf("b ran after a failed: %+v", sent)
			}
		})
	}
}

// scheduled is the retry job of node waiting in the queue.
func (e *env) scheduled(ctx context.Context, t *testing.T, node string) (jobs.StepArgs, time.Time) {
	t.Helper()
	var raw []byte
	var at time.Time
	err := e.pool.QueryRow(ctx, `SELECT args, scheduled_at FROM river_job
WHERE kind = 'engine.step' AND state = 'scheduled' AND args->>'node_id' = $1 ORDER BY id DESC LIMIT 1`, node).Scan(&raw, &at)
	if err != nil {
		t.Fatalf("no retry job for %s: %v", node, err)
	}
	var args jobs.StepArgs
	if err := json.Unmarshal(raw, &args); err != nil {
		t.Fatal(err)
	}
	return args, at
}

func (e *env) attempt(ctx context.Context, t *testing.T, runID uuid.UUID, node string) (status string, attempt int, code string) {
	t.Helper()
	var c *string
	err := e.pool.QueryRow(ctx, `SELECT status, attempt, error_code FROM run_steps WHERE run_id = $1 AND node_id = $2`, runID.String(), node).Scan(&status, &attempt, &c)
	if err != nil {
		t.Fatal(err)
	}
	if c != nil {
		code = *c
	}
	return status, attempt, code
}

func TestTransientErrorIsRetriedWithGrowingDelaysThenFails(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	e.connector.ExecuteFunc = func(remote.ExecuteRequest) (map[string]any, error) {
		return nil, remotetest.Error(apperr.ProviderUnavailable)
	}
	runID := e.start(ctx, t, map[string]any{}, reaction("a", "send_message", map[string]any{}))
	if err := e.work(ctx, runID.String(), "t", 0); err != nil {
		t.Fatal(err)
	}

	waits := []time.Duration{10 * time.Second, 15 * time.Second}
	for attempt := 1; attempt < maxAttempts; attempt++ {
		if err := e.work(ctx, runID.String(), "a", attempt); err != nil {
			t.Fatalf("attempt %d: %v", attempt, err)
		}
		if status, got, code := e.attempt(ctx, t, runID, "a"); status != "retrying" || got != attempt || code != "provider.unavailable" {
			t.Fatalf("after attempt %d: step %s, attempt %d, code %q", attempt, status, got, code)
		}
		if s := e.state(ctx, t, runID); s.status != "retrying" || s.finished {
			t.Fatalf("after attempt %d: run %+v", attempt, s)
		}
		args, at := e.scheduled(ctx, t, "a")
		if args.Attempt != attempt+1 || !at.Equal(now.Add(waits[attempt-1])) {
			t.Fatalf("after attempt %d: next job %+v at %v, want attempt %d in %v", attempt, args, at, attempt+1, waits[attempt-1])
		}
		if told := e.nextRetry(ctx, t, runID); told == nil || !told.Equal(at) {
			t.Fatalf("after attempt %d: the run announces %v, the job is due at %v", attempt, told, at)
		}
		// The same attempt delivered again calls nothing.
		if err := e.work(ctx, runID.String(), "a", attempt); err != nil {
			t.Fatal(err)
		}
		if n := len(e.connector.Effects()); n != attempt {
			t.Fatalf("after attempt %d: %d calls", attempt, n)
		}
		if runs, _ := e.counted(ctx, t, "failed"); runs != 0 {
			t.Fatalf("after attempt %d: %d runs counted, want none while it retries", attempt, runs)
		}
	}
	if err := e.work(ctx, runID.String(), "a", maxAttempts); err != nil {
		t.Fatalf("last attempt: %v", err)
	}
	if s := e.state(ctx, t, runID); s.status != "failed" || s.code != "provider.unavailable" || !s.finished {
		t.Fatalf("run = %+v", s)
	}
	if told := e.nextRetry(ctx, t, runID); told != nil {
		t.Fatalf("a failed run announces an attempt at %v", told)
	}
	if runs, _ := e.counted(ctx, t, "failed"); runs != 1 {
		t.Fatalf("%d failed runs counted, want one", runs)
	}
	if status, got, code := e.attempt(ctx, t, runID, "a"); status != "failed" || got != maxAttempts || code != "provider.unavailable" {
		t.Fatalf("step %s, attempt %d, code %q", status, got, code)
	}
	// Each attempt reached connector with the same key.
	effects := e.connector.Effects()
	if len(effects) != maxAttempts {
		t.Fatalf("%d calls, want %d", len(effects), maxAttempts)
	}
	for _, eff := range effects {
		if eff.IdempotencyKey != runID.String()+":a" {
			t.Fatalf("key %q", eff.IdempotencyKey)
		}
	}
}

func TestRetrySucceedsAndOldAttemptsDoNothing(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	calls := 0
	e.connector.ExecuteFunc = func(remote.ExecuteRequest) (map[string]any, error) {
		calls++
		if calls == 1 {
			return nil, remotetest.RateLimited(time.Minute)
		}
		return map[string]any{"message_id": "m"}, nil
	}
	runID := e.start(ctx, t, map[string]any{}, reaction("a", "send_message", map[string]any{}))
	if err := e.work(ctx, runID.String(), "t", 0); err != nil {
		t.Fatal(err)
	}
	if err := e.work(ctx, runID.String(), "a", 0); err != nil {
		t.Fatal(err)
	}
	// The provider asked for a minute: longer than the policy's 10s.
	if args, at := e.scheduled(ctx, t, "a"); args.Attempt != 2 || !at.Equal(now.Add(time.Minute)) {
		t.Fatalf("next job %+v at %v", args, at)
	}
	if err := e.work(ctx, runID.String(), "a", 2); err != nil {
		t.Fatal(err)
	}
	if s := e.state(ctx, t, runID); s.status != "succeeded" || s.steps["a"].status != "succeeded" {
		t.Fatalf("run = %+v", s)
	}
	// The first attempt delivered again, after the second one won.
	if err := e.work(ctx, runID.String(), "a", 1); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("%d calls to connector, want 2", calls)
	}
}

func TestShutdownFailsNothing(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	runID := e.start(ctx, t, map[string]any{}, reaction("a", "send_message", map[string]any{}))
	if err := e.work(ctx, runID.String(), "t", 1); err != nil {
		t.Fatal(err)
	}

	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if err := e.worker.Work(cancelled, &queue.Job[jobs.StepArgs]{Attempt: 1, MaxAttempts: 5, Args: jobs.StepArgs{RunID: runID.String(), NodeID: "a", Attempt: maxAttempts}}); err == nil {
		t.Fatal("Work() = nil with a cancelled context")
	}
	if s := e.state(ctx, t, runID); s.status != "running" || s.steps["a"].status != "" {
		t.Fatalf("run = %+v", s)
	}
}

func TestRunsThatCannotGoOn(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)

	for _, kind := range []remote.NodeKind{remote.Review, 99} {
		runID := e.start(ctx, t, map[string]any{}, remote.Node{ID: "u", Kind: kind})
		e.drain(ctx, t)
		if s := e.state(ctx, t, runID); s.status != "failed" || s.code != step.CodeUnsupportedNode {
			t.Errorf("kind %d: %+v", kind, s)
		}
	}

	runID := e.start(ctx, t, map[string]any{}, remote.Node{ID: "c", Kind: remote.Condition})
	e.drain(ctx, t)
	if s := e.state(ctx, t, runID); s.status != "failed" || s.code != condition.CodeInvalid {
		t.Errorf("condition without a test: %+v", s)
	}

	runID = e.start(ctx, t, map[string]any{})
	if err := e.work(ctx, runID.String(), "ghost", 1); err != nil {
		t.Fatal(err)
	}
	if s := e.state(ctx, t, runID); s.status != "failed" || s.code != step.CodeNodeNotFound {
		t.Errorf("unknown node: %+v", s)
	}

	runID = e.start(ctx, t, map[string]any{})
	e.workflows.Err = remotetest.Error(apperr.WorkflowNotFound)
	if err := e.work(ctx, runID.String(), "t", 1); err != nil {
		t.Fatal(err)
	}
	e.workflows.Err = nil
	if s := e.state(ctx, t, runID); s.status != "failed" || s.code != string(apperr.WorkflowNotFound) {
		t.Errorf("deleted workflow: %+v", s)
	}
}

func TestNothingToRun(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	runID := e.start(ctx, t, map[string]any{})
	e.drain(ctx, t)
	if s := e.state(ctx, t, runID); s.status != "succeeded" {
		t.Fatalf("trigger only: %+v", s)
	}

	// A finished run and an unknown run are left alone.
	for _, id := range []string{runID.String(), uuid.NewV7().String()} {
		if err := e.work(ctx, id, "t", 1); err != nil {
			t.Errorf("run %s: %v", id, err)
		}
	}
	if err := e.work(ctx, "nope", "t", 1); !queue.IsCancel(err) {
		t.Errorf("bad run id: %v, want a cancelled job", err)
	}
}

// conditional is t -> c, then c TRUE -> yes and c FALSE -> no (when withNo).
func (e *env) conditional(ctx context.Context, t *testing.T, labels any, test remote.Test, withNo bool) uuid.UUID {
	t.Helper()
	nodes := []remote.Node{
		{ID: "c", Kind: remote.Condition, Test: &test},
		reaction("yes", "send_message", map[string]any{"text": "bug {{ trigger.title }}"}),
	}
	edges := []remote.Edge{
		{From: "t", To: "c", Branch: remote.Next},
		{From: "c", To: "yes", Branch: remote.True},
	}
	if withNo {
		nodes = append(nodes, reaction("no", "send_message", map[string]any{"text": "other"}))
		edges = append(edges, remote.Edge{From: "c", To: "no", Branch: remote.False})
	}
	trigger := map[string]any{"title": "Crash"}
	if labels != nil {
		trigger["labels"] = labels
	}
	return e.startGraph(ctx, t, trigger, nodes, edges)
}

func TestConditionTakesOneBranch(t *testing.T) {
	tests := []struct {
		name   string
		labels any
		test   remote.Test
		ran    string
	}{
		{"holds", "bug,ui", remote.Test{Value: "{{ trigger.labels }}", Operator: remote.Contains, CompareTo: new("bug")}, "yes"},
		{"does not hold", "feature", remote.Test{Value: "{{ trigger.labels }}", Operator: remote.Contains, CompareTo: new("bug")}, "no"},
		{"a pre-release is not equal to false", true, remote.Test{Value: "{{ trigger.labels }}", Operator: remote.NotEquals, CompareTo: new("false")}, "yes"},
		{"a release is equal to false", false, remote.Test{Value: "{{ trigger.labels }}", Operator: remote.NotEquals, CompareTo: new("false")}, "no"},
		{"is empty on a missing value", nil, remote.Test{Value: "{{ trigger.labels }}", Operator: remote.IsEmpty}, "yes"},
		{"exists on a missing value", nil, remote.Test{Value: "{{ trigger.labels }}", Operator: remote.Exists}, "no"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			e := newEnv(t)
			runID := e.conditional(ctx, t, tt.labels, tt.test, true)
			e.drain(ctx, t)

			s := e.state(ctx, t, runID)
			other := map[string]string{"yes": "no", "no": "yes"}[tt.ran]
			if unused := s.steps[other]; unused.status != "skipped" || unused.skipped != "branch_not_taken" {
				t.Errorf("unused branch = %+v", unused)
			}
			if s.status != "succeeded" || len(s.steps) != 4 || s.steps[tt.ran].status != "succeeded" {
				t.Fatalf("run = %+v, want %s run", s, tt.ran)
			}
			effects := e.connector.Effects()
			if len(effects) != 1 || effects[0].IdempotencyKey != runID.String()+":"+tt.ran {
				t.Fatalf("effects = %+v, want only %s", effects, tt.ran)
			}
			c := s.steps["c"]
			if c.outputs["result"] != (tt.ran == "yes") || c.inputs["compare_to"] != *orEmpty(tt.test.CompareTo) {
				t.Fatalf("condition step = %+v", c)
			}
		})
	}
}

func orEmpty(s *string) *string {
	if s == nil {
		return new("")
	}
	return s
}

func TestEmptyBranchSucceeds(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	runID := e.conditional(ctx, t, "feature", remote.Test{Value: "{{ trigger.labels }}", Operator: remote.Equals, CompareTo: new("bug")}, false)
	e.drain(ctx, t)
	if s := e.state(ctx, t, runID); s.status != "succeeded" || !s.finished || len(s.steps) != 3 || s.steps["yes"].skipped != "branch_not_taken" {
		t.Fatalf("run = %+v", s)
	}
	if n := len(e.connector.Effects()); n != 0 {
		t.Fatalf("%d effects, want none", n)
	}
}

func TestUndecidableConditionFailsTheRun(t *testing.T) {
	tests := []struct {
		name   string
		labels any
		test   remote.Test
		code   string
	}{
		{"not a number", "many", remote.Test{Value: "{{ trigger.labels }}", Operator: remote.GreaterThan, CompareTo: new("3")}, condition.CodeNotANumber},
		{"missing value", nil, remote.Test{Value: "{{ trigger.labels }}", Operator: remote.Equals, CompareTo: new("bug")}, "template.missing_value"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			e := newEnv(t)
			runID := e.conditional(ctx, t, tt.labels, tt.test, true)
			e.drain(ctx, t)
			s := e.state(ctx, t, runID)
			if s.status != "failed" || s.code != tt.code || s.steps["c"].status != "failed" || len(e.connector.Effects()) != 0 {
				t.Fatalf("run = %+v, want failed with %s and no effect", s, tt.code)
			}
		})
	}
}

// A step delivered twice at once: the run is finished by the other execution
// while this one calls the provider.
// Two workers got the same attempt: the slower one drops what it did, whatever
// that is, and queues nothing more.
func TestAnAttemptRecordedMeanwhileIsNotRecordedAgain(t *testing.T) {
	for name, outcome := range map[string]error{"success": nil, "transient failure": remotetest.Error(apperr.ProviderUnavailable)} {
		for _, status := range []string{"retrying", "succeeded"} {
			t.Run(name+" after "+status, func(t *testing.T) {
				ctx := context.Background()
				e := newEnv(t)
				run := e.start(ctx, t, map[string]any{}, reaction("a", "send_message", map[string]any{}), reaction("b", "send_message", map[string]any{}))
				if err := e.work(ctx, run.String(), "t", 1); err != nil {
					t.Fatal(err)
				}
				var before string
				e.connector.ExecuteFunc = func(remote.ExecuteRequest) (map[string]any, error) {
					if _, err := e.pool.Exec(ctx, `INSERT INTO run_steps (id, run_id, node_id, status, outputs) VALUES (gen_random_uuid(), $1, 'a', $2, '{"by": "the other"}')`, run.String(), status); err != nil {
						return nil, err
					}
					before = e.rows(ctx, t, run)
					return map[string]any{}, outcome
				}
				if err := e.work(ctx, run.String(), "a", 1); err != nil {
					t.Fatalf("work = %v, want no error", err)
				}
				if after := e.rows(ctx, t, run); after != before {
					t.Errorf("the run changed:\n%s\n%s", before, after)
				}
				var queued int
				err := e.pool.QueryRow(ctx, `SELECT count(*) FROM river_job WHERE args->>'node_id' = 'b' OR (args->>'attempt')::int > 1`).Scan(&queued)
				if err != nil || queued != 0 {
					t.Errorf("%d jobs queued, %v, want none", queued, err)
				}
			})
		}
	}
}

// Without the graph, engine cannot name the nodes that follow: gateway does.
func TestARunWhoseWorkflowStaysDownFailsWithItsStepOnly(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	run := e.start(ctx, t, map[string]any{}, reaction("a", "send_message", map[string]any{}))
	e.workflows.Err = remotetest.Error(apperr.ServerUnavailable)
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if err := e.work(ctx, run.String(), "t", attempt); err != nil {
			t.Fatalf("attempt %d: %v", attempt, err)
		}
	}
	if s := e.state(ctx, t, run); s.status != "failed" || s.code != string(apperr.ServerUnavailable) || len(s.steps) != 1 || s.steps["t"].status != "failed" {
		t.Errorf("run = %+v", s)
	}
}

func TestAStepWhoseRunFinishedMeanwhileRecordsNothing(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	runID := e.start(ctx, t, map[string]any{}, reaction("a", "send_message", map[string]any{"text": "hi"}))
	e.connector.ExecuteFunc = func(remote.ExecuteRequest) (map[string]any, error) {
		_, err := e.pool.Exec(ctx, `UPDATE runs SET status = 'succeeded', finished_at = now() WHERE id = $1`, runID.String())
		return map[string]any{}, err
	}
	if err := e.work(ctx, runID.String(), "a", 1); err != nil {
		t.Fatalf("work = %v, want no error", err)
	}
	if s := e.state(ctx, t, runID); s.status != "succeeded" || len(s.steps) != 0 {
		t.Fatalf("run = %+v, want it left as it was", s)
	}
}
