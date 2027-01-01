package grpcapi_test

import (
	"context"
	"log/slog"
	"testing"
	"time"
	"uuid"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	"github.com/Chezrush/AREA/server/internal/engine/grpcapi"
	"github.com/Chezrush/AREA/server/internal/engine/runs"
	"github.com/Chezrush/AREA/server/internal/engine/store/storetest"
	"github.com/Chezrush/AREA/server/internal/platform/authtoken"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
)

func TestGetRunStats(t *testing.T) {
	ctx := context.Background()
	pool := storetest.NewPool(t)
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	srv := grpcapi.New(nil, nil, runs.New(pool, clock.NewFake(now)), nil, slog.New(slog.DiscardHandler))

	user, hook, event, workflow := uuid.NewV7(), uuid.NewV7(), uuid.NewV7(), uuid.NewV7()
	_, err := pool.Exec(ctx, `
INSERT INTO hooks (id, workflow_id, revision, user_id, workflow_version_id, trigger_node_id,
                   provider_id, trigger_id, connection_id, enabled, poll_interval, next_poll_at)
VALUES ($1, $2, 1, $3, gen_random_uuid(), 'trigger', 'github', 'new_issue', gen_random_uuid(),
        true, interval '1 minute', now())`, hook.String(), workflow.String(), user.String())
	if err != nil {
		t.Fatal(err)
	}
	_, err = pool.Exec(ctx, `
INSERT INTO hook_events (id, hook_id, external_id, occurred_at) VALUES ($1, $2, '1', now())`, event.String(), hook.String())
	if err != nil {
		t.Fatal(err)
	}
	_, err = pool.Exec(ctx, `
INSERT INTO runs (id, workflow_id, workflow_version_id, user_id, hook_event_id, status, created_at, finished_at)
VALUES (gen_random_uuid(), $1, gen_random_uuid(), $2, $3, 'failed', $4, $4::timestamptz + interval '2 seconds')`,
		workflow.String(), user.String(), event.String(), now)
	if err != nil {
		t.Fatal(err)
	}
	mine := authtoken.WithUser(ctx, user.String())

	got, err := srv.GetRunStats(mine, &enginev1.GetRunStatsRequest{From: "2026-12-22"})
	if err != nil {
		t.Fatal(err)
	}
	c := got.GetCounts()
	if got.GetFrom() != "2026-12-22" || got.GetTo() != "2026-12-23" || got.GetFailureRate() != 1 || got.GetLongestSeconds() != 2 ||
		c.GetTotal() != 1 || c.GetFailed() != 1 || c.GetSucceeded() != 0 || c.GetRejected() != 0 || c.GetExpired() != 0 {
		t.Errorf("GetRunStats() = %v", got)
	}
	if days := got.GetDays(); len(days) != 2 || days[1].GetCounts().GetFailed() != 1 ||
		days[1].GetP50Seconds() != 2 || days[1].GetP95Seconds() != 2 || days[0].P50Seconds != nil {
		t.Errorf("days = %v", days)
	}
	if f := got.GetFailingWorkflows(); len(f) != 1 || f[0].GetWorkflowId() != workflow.String() ||
		f[0].GetFailed() != 1 || f[0].GetFinished() != 1 {
		t.Errorf("failing workflows = %v", f)
	}

	other, err := srv.GetRunStats(authtoken.WithUser(ctx, uuid.NewV7().String()), &enginev1.GetRunStatsRequest{WorkflowId: workflow.String()})
	if err != nil || other.GetCounts().GetTotal() != 0 || len(other.GetFailingWorkflows()) != 0 || other.FailureRate != nil || other.LongestSeconds != nil {
		t.Errorf("another user = %v, %v", other, err)
	}

	// 91 days: refused on the field "from".
	_, err = srv.GetRunStats(mine, &enginev1.GetRunStatsRequest{From: "2026-09-24", To: "2026-12-23"})
	assertError(t, err, codes.InvalidArgument, "request.validation_failed")
	var fields []string
	for _, detail := range status.Convert(err).Details() {
		if bad, ok := detail.(*errdetails.BadRequest); ok {
			for _, v := range bad.GetFieldViolations() {
				fields = append(fields, v.GetField())
			}
		}
	}
	if len(fields) != 1 || fields[0] != "/from" {
		t.Errorf("invalid fields = %v, want /from", fields)
	}

	_, err = srv.GetRunStats(mine, &enginev1.GetRunStatsRequest{WorkflowId: "nope"})
	assertError(t, err, codes.InvalidArgument, "request.invalid")
	_, err = srv.GetRunStats(ctx, &enginev1.GetRunStatsRequest{})
	assertError(t, err, codes.Unauthenticated, "auth.unauthenticated")

	pool.Close()
	_, err = srv.GetRunStats(mine, &enginev1.GetRunStatsRequest{})
	assertError(t, err, codes.Unavailable, "engine.unavailable")
}
