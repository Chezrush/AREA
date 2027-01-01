package grpcapi_test

import (
	"context"
	"log/slog"
	"testing"
	"time"
	"uuid"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/grpc/codes"
	"google.golang.org/protobuf/testing/protocmp"
	"google.golang.org/protobuf/types/known/timestamppb"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	"github.com/Chezrush/AREA/server/internal/engine/grpcapi"
	"github.com/Chezrush/AREA/server/internal/engine/runs"
	"github.com/Chezrush/AREA/server/internal/engine/store/storetest"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
)

func TestLatestRuns(t *testing.T) {
	ctx := context.Background()
	pool := storetest.NewPool(t)
	srv := grpcapi.New(nil, nil, runs.New(pool, clock.System{}), nil, slog.New(slog.DiscardHandler))
	at := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)

	user, stranger, hook := uuid.NewV7(), uuid.NewV7(), uuid.NewV7()
	_, err := pool.Exec(ctx, `
INSERT INTO hooks (id, workflow_id, revision, user_id, workflow_version_id, trigger_node_id,
                   provider_id, trigger_id, connection_id, enabled, poll_interval, next_poll_at)
VALUES ($1, gen_random_uuid(), 1, $2, gen_random_uuid(), 'trigger', 'github', 'new_issue', gen_random_uuid(),
        true, interval '1 minute', now())`, hook.String(), user.String())
	if err != nil {
		t.Fatal(err)
	}
	add := func(owner, workflow uuid.UUID, state string, createdAt time.Time, steps ...string) *enginev1.LatestRun {
		t.Helper()
		run, version, event := uuid.NewV7(), uuid.NewV7(), uuid.NewV7()
		if _, err := pool.Exec(ctx, `
INSERT INTO hook_events (id, hook_id, external_id, occurred_at) VALUES ($1, $2, $3, now())`,
			event.String(), hook.String(), event.String()); err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, `
INSERT INTO runs (id, workflow_id, workflow_version_id, user_id, hook_event_id, status, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			run.String(), workflow.String(), version.String(), owner.String(), event.String(), "running", createdAt); err != nil {
			t.Fatal(err)
		}
		latest := &enginev1.LatestRun{
			WorkflowId: workflow.String(), RunId: run.String(), WorkflowVersionId: version.String(), CreatedAt: timestamppb.New(createdAt),
		}
		for i, node := range steps {
			if _, err := pool.Exec(ctx, `
INSERT INTO run_steps (id, run_id, node_id, status, created_at) VALUES (gen_random_uuid(), $1, $2, 'succeeded', $3)`,
				run.String(), node, createdAt.Add(time.Duration(i)*time.Second)); err != nil {
				t.Fatal(err)
			}
			latest.NodeId = node
		}
		// The steps of a finished run cannot change: its status comes last.
		if _, err := pool.Exec(ctx, `UPDATE runs SET status = $2 WHERE id = $1`, run.String(), state); err != nil {
			t.Fatal(err)
		}
		return latest
	}

	busy, quiet, shared, never := uuid.NewV7(), uuid.NewV7(), uuid.NewV7(), uuid.NewV7()
	add(user, busy, "failed", at, "trigger", "2")
	running := add(user, busy, "running", at.Add(time.Minute), "trigger", "c", "2")
	running.Status = enginev1.RunStatus_RUN_STATUS_RUNNING
	if _, err := pool.Exec(ctx, `
INSERT INTO run_steps (id, run_id, node_id, status, created_at) VALUES (gen_random_uuid(), $1, 'other', 'skipped', $2)`,
		running.GetRunId(), at.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	queued := add(user, quiet, "queued", at)
	queued.Status = enginev1.RunStatus_RUN_STATUS_QUEUED
	add(stranger, shared, "failed", at)

	ask := &enginev1.LatestRunsRequest{UserId: user.String()}
	for _, id := range []uuid.UUID{busy, quiet, shared, never} {
		ask.WorkflowIds = append(ask.WorkflowIds, id.String())
	}
	// No token: the caller names the user.
	got, err := srv.LatestRuns(ctx, ask)
	if err != nil {
		t.Fatal(err)
	}
	want := &enginev1.LatestRunsResponse{Runs: []*enginev1.LatestRun{running, queued}}
	byID := protocmp.SortRepeated(func(a, b *enginev1.LatestRun) bool { return a.GetWorkflowId() < b.GetWorkflowId() })
	if diff := cmp.Diff(want, got, protocmp.Transform(), byID); diff != "" {
		t.Errorf("(-want +got):\n%s", diff)
	}

	for name, bad := range map[string]*enginev1.LatestRunsRequest{
		"user":     {UserId: "me"},
		"workflow": {UserId: user.String(), WorkflowIds: []string{"one"}},
		"too many": {UserId: user.String(), WorkflowIds: make([]string, 1001)},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := srv.LatestRuns(ctx, bad)
			assertError(t, err, codes.InvalidArgument, "request.invalid")
		})
	}
	pool.Close()
	_, err = srv.LatestRuns(ctx, ask)
	assertError(t, err, codes.Unavailable, "engine.unavailable")
}
