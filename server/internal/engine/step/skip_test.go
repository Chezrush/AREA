package step_test

import (
	"context"
	"testing"
	"time"
	"uuid"

	"google.golang.org/grpc/status"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	"github.com/Chezrush/AREA/server/internal/engine/remote"
	"github.com/Chezrush/AREA/server/internal/engine/remote/remotetest"
	"github.com/Chezrush/AREA/server/internal/engine/runs"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
)

// detail reads a run as the history does.
func (e *env) detail(ctx context.Context, t *testing.T, runID uuid.UUID) map[string]runs.Step {
	t.Helper()
	run, err := runs.New(e.pool, clock.System{}).Get(ctx, e.user, runID)
	if err != nil {
		t.Fatal(err)
	}
	steps := map[string]runs.Step{}
	for _, s := range run.Steps {
		steps[s.NodeID] = s
	}
	return steps
}

func TestTheStepsAfterAFailureAreSkipped(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	e.connector.ExecuteFunc = func(req remote.ExecuteRequest) (map[string]any, error) {
		if req.ReactionID == "refused" {
			return nil, remotetest.Error(apperr.ProviderRejected)
		}
		return map[string]any{}, nil
	}
	runID := e.start(ctx, t, map[string]any{}, reaction("2", "send_message", nil), reaction("3", "send_message", nil),
		reaction("4", "refused", nil), reaction("5", "send_message", nil), reaction("6", "send_message", nil))
	e.drain(ctx, t)

	steps := e.detail(ctx, t, runID)
	if len(steps) != 6 || steps["3"].Status != "succeeded" || steps["4"].Status != "failed" || steps["4"].SkippedReason != "" {
		t.Fatalf("steps = %+v", steps)
	}
	for _, node := range []string{"5", "6"} {
		if s := steps[node]; s.Status != "skipped" || s.SkippedReason != "previous_failed" {
			t.Errorf("step %s = %+v", node, s)
		}
	}
	if n := len(e.connector.Effects()); n != 3 {
		t.Errorf("%d effects, want 3", n)
	}
}

func TestAFailedConditionSkipsBothBranches(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	runID := e.conditional(ctx, t, nil, remote.Test{Value: "{{ trigger.labels }}", Operator: remote.Equals, CompareTo: new("bug")}, true)
	e.drain(ctx, t)
	steps := e.detail(ctx, t, runID)
	for _, node := range []string{"yes", "no"} {
		if steps[node].SkippedReason != "previous_failed" {
			t.Errorf("step %s = %+v", node, steps[node])
		}
	}
}

func TestARetriedStepKeepsEveryAttemptAndTheLastAnswer(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	refused, err := status.Convert(remotetest.RateLimited(90 * time.Second)).WithDetails(&connectorv1.ProviderFailure{HttpStatus: 429})
	if err != nil {
		t.Fatal(err)
	}
	fails := true
	e.connector.ExecuteFunc = func(remote.ExecuteRequest) (map[string]any, error) {
		if fails {
			return nil, refused.Err()
		}
		return map[string]any{}, nil
	}
	runID := e.start(ctx, t, map[string]any{}, reaction("a", "send_message", nil), reaction("b", "send_message", nil))
	for _, step := range []struct {
		node    string
		attempt int
	}{{"t", 1}, {"a", 1}, {"a", 1}} { // the second delivery of an attempt adds nothing
		if err := e.work(ctx, runID.String(), step.node, step.attempt); err != nil {
			t.Fatal(err)
		}
	}
	a := e.detail(ctx, t, runID)["a"]
	if want := (runs.Failure{Status: 429, RetryAfter: 90 * time.Second}); a.Failure == nil || *a.Failure != want {
		t.Errorf("failure = %+v, want %+v", a.Failure, want)
	}

	fails = false
	if err := e.work(ctx, runID.String(), "a", 2); err != nil {
		t.Fatal(err)
	}
	if err := e.work(ctx, runID.String(), "b", 1); err != nil {
		t.Fatal(err)
	}
	steps := e.detail(ctx, t, runID)
	a = steps["a"]
	if len(a.Attempts) != 2 || a.Attempts[0].ErrorCode != "provider.rate_limited" || a.Attempts[1].ErrorCode != "" ||
		a.Attempts[0].Number != 1 || a.Attempts[1].Number != 2 || !a.Attempts[0].StartedAt.Equal(now) || a.Failure != nil {
		t.Errorf("retried step = %+v", a)
	}
	if b := steps["b"]; b.Status != "succeeded" || b.Attempts != nil {
		t.Errorf("step that succeeded at once = %+v", b)
	}
	if _, err := e.pool.Exec(ctx, `UPDATE run_step_attempts SET error_code = 'x' WHERE run_id = $1`, runID.String()); err == nil {
		t.Error("an attempt of a finished run changed")
	}
}
