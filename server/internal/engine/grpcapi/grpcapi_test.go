package grpcapi_test

import (
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"
	"uuid"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	"github.com/Chezrush/AREA/server/internal/engine/grpcapi"
	"github.com/Chezrush/AREA/server/internal/engine/hooks"
	"github.com/Chezrush/AREA/server/internal/engine/ingest"
	"github.com/Chezrush/AREA/server/internal/engine/runs"
	"github.com/Chezrush/AREA/server/internal/engine/store/storetest"
	"github.com/Chezrush/AREA/server/internal/platform/authtoken"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
	"github.com/Chezrush/AREA/server/internal/platform/queue"
	"github.com/Chezrush/AREA/server/internal/platform/queue/riverq"
)

func TestRecordEvents(t *testing.T) {
	ctx := context.Background()
	pool := storetest.NewPool(t)
	q, err := riverq.New(pool, queue.Config{Concurrency: 1, DefaultMaxAttempts: 3}, nil)
	if err != nil {
		t.Fatal(err)
	}
	srv := grpcapi.New(ingest.New(pool, q), hooks.New(pool, clock.System{}, time.Minute), runs.New(pool, clock.System{}), nil, slog.New(slog.DiscardHandler))

	hook := uuid.NewV7()
	_, err = pool.Exec(ctx, `
INSERT INTO hooks (id, workflow_id, revision, user_id, workflow_version_id, trigger_node_id,
                   provider_id, trigger_id, connection_id, enabled, poll_interval, next_poll_at)
VALUES ($1, gen_random_uuid(), 1, gen_random_uuid(), gen_random_uuid(), 'trigger',
        'github', 'new_issue', gen_random_uuid(), true, interval '1 minute', now())`, hook.String())
	if err != nil {
		t.Fatal(err)
	}
	outputs, _ := structpb.NewStruct(map[string]any{"title": "Bug"})
	ev := &enginev1.Event{ExternalId: "42", OccurredAt: timestamppb.New(time.Now()), Outputs: outputs}

	resp, err := srv.RecordEvents(ctx, &enginev1.RecordEventsRequest{HookId: hook.String(), Events: []*enginev1.Event{ev, ev}})
	if err != nil {
		t.Fatalf("RecordEvents() = %v", err)
	}
	r := resp.GetResults()
	if len(r) != 2 || r[0].GetStatus() != enginev1.EventStatus_EVENT_STATUS_CREATED || r[0].GetRunId() == "" ||
		r[1].GetStatus() != enginev1.EventStatus_EVENT_STATUS_DUPLICATE || r[1].GetRunId() != "" {
		t.Fatalf("results = %v", r)
	}

	tests := []struct {
		name   string
		req    *enginev1.RecordEventsRequest
		code   codes.Code
		reason string
	}{
		{"bad hook id", &enginev1.RecordEventsRequest{HookId: "nope"}, codes.InvalidArgument, "hook.invalid_id"},
		{"unknown hook", &enginev1.RecordEventsRequest{HookId: uuid.NewV7().String(), Events: []*enginev1.Event{ev}}, codes.NotFound, "hook.not_found"},
		{"no external id", &enginev1.RecordEventsRequest{HookId: hook.String(), Events: []*enginev1.Event{{OccurredAt: ev.GetOccurredAt()}}}, codes.InvalidArgument, "event.invalid"},
		{"no occurred_at", &enginev1.RecordEventsRequest{HookId: hook.String(), Events: []*enginev1.Event{{ExternalId: "1"}}}, codes.InvalidArgument, "event.invalid"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := srv.RecordEvents(ctx, tt.req)
			assertError(t, err, tt.code, tt.reason)
		})
	}

	pool.Close()
	_, err = srv.RecordEvents(ctx, &enginev1.RecordEventsRequest{HookId: hook.String(), Events: []*enginev1.Event{ev}})
	assertError(t, err, codes.Unavailable, "engine.unavailable")
}

func TestSetHook(t *testing.T) {
	ctx := context.Background()
	pool := storetest.NewPool(t)
	srv := grpcapi.New(nil, hooks.New(pool, clock.System{}, time.Minute), nil, nil, slog.New(slog.DiscardHandler))

	params, _ := structpb.NewStruct(map[string]any{"repo": "a/b"})
	valid := func() *enginev1.SetHookRequest {
		return &enginev1.SetHookRequest{
			WorkflowId: uuid.NewV7().String(), Revision: 1, UserId: uuid.NewV7().String(),
			WorkflowVersionId: uuid.NewV7().String(), Enabled: true, TriggerNodeId: "trigger",
			ProviderId: "github", TriggerId: "new_issue", ConnectionId: uuid.NewV7().String(), Params: params,
		}
	}

	req := valid()
	first, err := srv.SetHook(ctx, req)
	if err != nil || !first.GetApplied() || first.GetHookId() == "" {
		t.Fatalf("SetHook() = %v, %v", first, err)
	}
	replay, err := srv.SetHook(ctx, req)
	if err != nil || replay.GetApplied() || replay.GetHookId() != first.GetHookId() {
		t.Fatalf("replayed SetHook() = %v, %v", replay, err)
	}

	stranger := valid()
	stranger.WorkflowId, stranger.Revision = req.GetWorkflowId(), 2
	_, err = srv.SetHook(ctx, stranger)
	assertError(t, err, codes.NotFound, "hook.not_found")

	noConnection := valid()
	noConnection.ConnectionId = ""
	if resp, err := srv.SetHook(ctx, noConnection); err != nil || !resp.GetApplied() {
		t.Fatalf("SetHook() without connection = %v, %v", resp, err)
	}

	tests := []struct {
		name   string
		change func(*enginev1.SetHookRequest)
	}{
		{"bad workflow id", func(r *enginev1.SetHookRequest) { r.WorkflowId = "nope" }},
		{"nil user id", func(r *enginev1.SetHookRequest) { r.UserId = "00000000-0000-0000-0000-000000000000" }},
		{"no version id", func(r *enginev1.SetHookRequest) { r.WorkflowVersionId = "" }},
		{"bad connection id", func(r *enginev1.SetHookRequest) { r.ConnectionId = "x" }},
		{"revision 0", func(r *enginev1.SetHookRequest) { r.Revision = 0 }},
		{"no trigger node", func(r *enginev1.SetHookRequest) { r.TriggerNodeId = "" }},
		{"no provider", func(r *enginev1.SetHookRequest) { r.ProviderId = "" }},
		{"no trigger", func(r *enginev1.SetHookRequest) { r.TriggerId = "" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := valid()
			tt.change(r)
			_, err := srv.SetHook(ctx, r)
			assertError(t, err, codes.InvalidArgument, "request.invalid")
		})
	}

	pool.Close()
	_, err = srv.SetHook(ctx, valid())
	assertError(t, err, codes.Unavailable, "engine.unavailable")
}

func TestRunHistory(t *testing.T) {
	ctx := context.Background()
	pool := storetest.NewPool(t)
	q, err := riverq.New(pool, queue.Config{Concurrency: 1, DefaultMaxAttempts: 3}, nil)
	if err != nil {
		t.Fatal(err)
	}
	srv := grpcapi.New(ingest.New(pool, q), nil, runs.New(pool, clock.System{}), nil, slog.New(slog.DiscardHandler))

	user, hook, workflow := uuid.NewV7(), uuid.NewV7(), uuid.NewV7()
	_, err = pool.Exec(ctx, `
INSERT INTO hooks (id, workflow_id, revision, user_id, workflow_version_id, trigger_node_id,
                   provider_id, trigger_id, connection_id, enabled, poll_interval, next_poll_at)
VALUES ($1, $2, 1, $3, gen_random_uuid(), 'trigger', 'github', 'new_issue', gen_random_uuid(),
        true, interval '1 minute', now())`, hook.String(), workflow.String(), user.String())
	if err != nil {
		t.Fatal(err)
	}
	outputs, _ := structpb.NewStruct(map[string]any{"title": "Bug"})
	var events []*enginev1.Event
	for _, id := range []string{"1", "2", "3"} {
		events = append(events, &enginev1.Event{ExternalId: id, OccurredAt: timestamppb.Now(), Outputs: outputs})
	}
	if _, err := srv.RecordEvents(ctx, &enginev1.RecordEventsRequest{HookId: hook.String(), Events: events}); err != nil {
		t.Fatal(err)
	}
	mine := authtoken.WithUser(ctx, user.String())

	first, err := srv.ListRuns(mine, &enginev1.ListRunsRequest{Limit: 2})
	if err != nil || len(first.GetRuns()) != 2 || first.GetNextCursor() == "" {
		t.Fatalf("ListRuns(limit 2) = %v, %v", first, err)
	}
	r := first.GetRuns()[0]
	if r.GetWorkflowId() != workflow.String() || r.GetStatus() != enginev1.RunStatus_RUN_STATUS_QUEUED ||
		r.GetTriggerOutputs() != nil || r.GetCreatedAt() == nil || r.GetStartedAt() != nil {
		t.Fatalf("run = %v", r)
	}
	rest, err := srv.ListRuns(mine, &enginev1.ListRunsRequest{Cursor: first.GetNextCursor(), WorkflowId: workflow.String()})
	if err != nil || len(rest.GetRuns()) != 1 || rest.GetNextCursor() != "" {
		t.Fatalf("second page = %v, %v", rest, err)
	}

	got, err := srv.GetRun(mine, &enginev1.GetRunRequest{RunId: r.GetId()})
	if err != nil || got.GetRun().GetId() != r.GetId() || len(got.GetRun().GetSteps()) != 0 ||
		got.GetRun().GetTriggerOutputs().AsMap()["title"] != "Bug" {
		t.Fatalf("GetRun() = %v, %v", got, err)
	}

	_, err = pool.Exec(ctx, `
INSERT INTO run_steps (id, run_id, node_id, status, attempt, created_at)
VALUES (gen_random_uuid(), $1, 'trigger', 'succeeded', 1, now()),
       (gen_random_uuid(), $1, '2', 'failed', 3, now() + interval '1 second')`, r.GetId())
	if err != nil {
		t.Fatal(err)
	}
	_, err = pool.Exec(ctx, `
INSERT INTO run_steps (id, run_id, node_id, status, attempt)
VALUES (gen_random_uuid(), $1, '2', 'retrying', 1)`, first.GetRuns()[1].GetId())
	if err != nil {
		t.Fatal(err)
	}
	listed, err := srv.ListRuns(mine, &enginev1.ListRunsRequest{})
	if err != nil || len(listed.GetRuns()) != 3 {
		t.Fatalf("ListRuns() = %v, %v", listed, err)
	}
	for _, run := range listed.GetRuns() {
		want := ""
		if run.GetId() == r.GetId() {
			want = "2"
		}
		if run.GetFailedNodeId() != want {
			t.Errorf("run %s: failed node %q, want %q", run.GetId(), run.GetFailedNodeId(), want)
		}
	}
	got, err = srv.GetRun(mine, &enginev1.GetRunRequest{RunId: r.GetId()})
	if err != nil || got.GetRun().GetFailedNodeId() != "2" || len(got.GetRun().GetSteps()) != 2 {
		t.Fatalf("GetRun() of a failed run = %v, %v", got, err)
	}

	stranger := authtoken.WithUser(ctx, uuid.NewV7().String())
	if others, err := srv.ListRuns(stranger, &enginev1.ListRunsRequest{}); err != nil || len(others.GetRuns()) != 0 {
		t.Fatalf("another user's ListRuns() = %v, %v", others, err)
	}

	for name, tt := range map[string]struct {
		request *enginev1.ListRunsRequest
		want    int
	}{
		"queued": {&enginev1.ListRunsRequest{
			Statuses: []enginev1.RunStatus{enginev1.RunStatus_RUN_STATUS_QUEUED}, WorkflowIds: []string{workflow.String()},
		}, 3},
		"review":    {&enginev1.ListRunsRequest{Group: enginev1.RunGroup_RUN_GROUP_REVIEW}, 0},
		"attention": {&enginev1.ListRunsRequest{Group: enginev1.RunGroup_RUN_GROUP_ATTENTION}, 0},
		"future":    {&enginev1.ListRunsRequest{From: timestamppb.New(time.Now().Add(time.Hour))}, 0},
		"past":      {&enginev1.ListRunsRequest{To: timestamppb.New(time.Now().Add(-time.Hour))}, 0},
	} {
		if list, err := srv.ListRuns(mine, tt.request); err != nil || len(list.GetRuns()) != tt.want {
			t.Errorf("%s: %d runs, %v, want %d", name, len(list.GetRuns()), err, tt.want)
		}
	}
	counts, err := srv.CountRuns(mine, &enginev1.CountRunsRequest{WorkflowId: workflow.String()})
	if err != nil || counts.GetTotal() != 3 || counts.GetQueued() != 3 || counts.GetFailed() != 0 {
		t.Errorf("CountRuns() = %v, %v", counts, err)
	}
	if others, err := srv.CountRuns(stranger, &enginev1.CountRunsRequest{WorkflowId: workflow.String()}); err != nil || others.GetTotal() != 0 {
		t.Errorf("another user's CountRuns() = %v, %v", others, err)
	}

	tests := []struct {
		name   string
		call   func() error
		code   codes.Code
		reason string
	}{
		{"another user's run", func() error { _, err := srv.GetRun(stranger, &enginev1.GetRunRequest{RunId: r.GetId()}); return err }, codes.NotFound, "run.not_found"},
		{"bad run id", func() error { _, err := srv.GetRun(mine, &enginev1.GetRunRequest{RunId: "x"}); return err }, codes.NotFound, "run.not_found"},
		{"limit too high", func() error { _, err := srv.ListRuns(mine, &enginev1.ListRunsRequest{Limit: 101}); return err }, codes.InvalidArgument, "request.invalid"},
		{"negative limit", func() error { _, err := srv.ListRuns(mine, &enginev1.ListRunsRequest{Limit: -1}); return err }, codes.InvalidArgument, "request.invalid"},
		{"bad cursor", func() error { _, err := srv.ListRuns(mine, &enginev1.ListRunsRequest{Cursor: "x"}); return err }, codes.InvalidArgument, "request.invalid"},
		{"bad workflow id", func() error { _, err := srv.ListRuns(mine, &enginev1.ListRunsRequest{WorkflowId: "x"}); return err }, codes.InvalidArgument, "request.invalid"},
		{"too many workflows", func() error {
			_, err := srv.ListRuns(mine, &enginev1.ListRunsRequest{WorkflowIds: make([]string, 1001)})
			return err
		}, codes.InvalidArgument, "request.invalid"},
		{"bad id among the workflows", func() error {
			_, err := srv.CountRuns(mine, &enginev1.CountRunsRequest{WorkflowIds: []string{"x"}})
			return err
		}, codes.InvalidArgument, "request.invalid"},
		{"unknown status", func() error {
			_, err := srv.ListRuns(mine, &enginev1.ListRunsRequest{Statuses: []enginev1.RunStatus{0}})
			return err
		}, codes.InvalidArgument, "request.invalid"},
		{"unknown group", func() error { _, err := srv.ListRuns(mine, &enginev1.ListRunsRequest{Group: 9}); return err }, codes.InvalidArgument, "request.invalid"},
		{"list of a period upside down", func() error {
			_, err := srv.ListRuns(mine, &enginev1.ListRunsRequest{From: timestamppb.New(time.Unix(2, 0)), To: timestamppb.New(time.Unix(1, 0))})
			return err
		}, codes.InvalidArgument, "request.validation_failed"},
		{"count of a period upside down", func() error {
			_, err := srv.CountRuns(mine, &enginev1.CountRunsRequest{From: timestamppb.New(time.Unix(2, 0)), To: timestamppb.New(time.Unix(1, 0))})
			return err
		}, codes.InvalidArgument, "request.validation_failed"},
		{"start without a user", func() error { _, err := srv.StartRun(ctx, &enginev1.StartRunRequest{}); return err }, codes.Unauthenticated, "auth.unauthenticated"},
		{"start with a bad version", func() error {
			_, err := srv.StartRun(mine, &enginev1.StartRunRequest{WorkflowId: workflow.String(), WorkflowVersionId: "x"})
			return err
		}, codes.InvalidArgument, "request.invalid"},
		{"start with a bad workflow", func() error {
			_, err := srv.StartRun(mine, &enginev1.StartRunRequest{WorkflowId: "x", WorkflowVersionId: workflow.String()})
			return err
		}, codes.InvalidArgument, "request.invalid"},
		{"start another user's workflow", func() error {
			_, err := srv.StartRun(stranger, &enginev1.StartRunRequest{WorkflowId: workflow.String(), WorkflowVersionId: workflow.String(), TriggerNodeId: "t"})
			return err
		}, codes.NotFound, "workflow.not_found"},
		{"start without a trigger node", func() error {
			_, err := srv.StartRun(mine, &enginev1.StartRunRequest{WorkflowId: workflow.String(), WorkflowVersionId: workflow.String()})
			return err
		}, codes.InvalidArgument, "request.invalid"},
		{"start with a null character in the key", func() error {
			_, err := srv.StartRun(mine, &enginev1.StartRunRequest{WorkflowId: workflow.String(), WorkflowVersionId: workflow.String(), TriggerNodeId: "t", IdempotencyKey: "a\x00"})
			return err
		}, codes.InvalidArgument, "request.invalid"},
		{"find a started run without a user", func() error {
			_, err := srv.FindStartedRun(ctx, &enginev1.FindStartedRunRequest{WorkflowId: workflow.String(), IdempotencyKey: "k"})
			return err
		}, codes.Unauthenticated, "auth.unauthenticated"},
		{"find a started run without a key", func() error {
			_, err := srv.FindStartedRun(mine, &enginev1.FindStartedRunRequest{WorkflowId: workflow.String()})
			return err
		}, codes.InvalidArgument, "request.invalid"},
		{"find a started run with a long key", func() error {
			_, err := srv.FindStartedRun(mine, &enginev1.FindStartedRunRequest{WorkflowId: workflow.String(), IdempotencyKey: strings.Repeat("k", 256)})
			return err
		}, codes.InvalidArgument, "request.invalid"},
		{"replay without a user", func() error { _, err := srv.ReplayRun(ctx, &enginev1.ReplayRunRequest{}); return err }, codes.Unauthenticated, "auth.unauthenticated"},
		{"replay a bad id", func() error { _, err := srv.ReplayRun(mine, &enginev1.ReplayRunRequest{RunId: "x"}); return err }, codes.NotFound, "run.not_found"},
		{"replay another user's run", func() error {
			_, err := srv.ReplayRun(stranger, &enginev1.ReplayRunRequest{RunId: r.GetId()})
			return err
		}, codes.NotFound, "run.not_found"},
		{"replay with a long key", func() error {
			_, err := srv.ReplayRun(mine, &enginev1.ReplayRunRequest{RunId: r.GetId(), IdempotencyKey: strings.Repeat("k", 256)})
			return err
		}, codes.InvalidArgument, "request.invalid"},
		{"replay with a null character", func() error {
			_, err := srv.ReplayRun(mine, &enginev1.ReplayRunRequest{RunId: r.GetId(), IdempotencyKey: "a\x00"})
			return err
		}, codes.InvalidArgument, "request.invalid"},
		{"replay a queued run", func() error {
			_, err := srv.ReplayRun(mine, &enginev1.ReplayRunRequest{RunId: r.GetId()})
			return err
		}, codes.FailedPrecondition, "run.not_replayable"},
		{"count without a user", func() error { _, err := srv.CountRuns(ctx, &enginev1.CountRunsRequest{}); return err }, codes.Unauthenticated, "auth.unauthenticated"},
		{"no user", func() error { _, err := srv.ListRuns(ctx, &enginev1.ListRunsRequest{}); return err }, codes.Unauthenticated, "auth.unauthenticated"},
		{"user not a UUID", func() error {
			_, err := srv.GetRun(authtoken.WithUser(ctx, "x"), &enginev1.GetRunRequest{RunId: r.GetId()})
			return err
		}, codes.Unauthenticated, "auth.unauthenticated"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assertError(t, tt.call(), tt.code, tt.reason) })
	}

	pool.Close()
	_, err = srv.ListRuns(mine, &enginev1.ListRunsRequest{})
	assertError(t, err, codes.Unavailable, "engine.unavailable")
	_, err = srv.ReplayRun(mine, &enginev1.ReplayRunRequest{RunId: r.GetId()})
	assertError(t, err, codes.Unavailable, "engine.unavailable")
	_, err = srv.StartRun(mine, &enginev1.StartRunRequest{WorkflowId: workflow.String(), WorkflowVersionId: workflow.String(), TriggerNodeId: "t"})
	assertError(t, err, codes.Unavailable, "engine.unavailable")
	_, err = srv.CountRuns(mine, &enginev1.CountRunsRequest{})
	assertError(t, err, codes.Unavailable, "engine.unavailable")
	_, err = srv.GetRun(mine, &enginev1.GetRunRequest{RunId: r.GetId()})
	assertError(t, err, codes.Unavailable, "engine.unavailable")
}

func assertError(t *testing.T, err error, code codes.Code, reason string) {
	t.Helper()
	st := status.Convert(err)
	if st.Code() != code {
		t.Fatalf("code = %v, want %v (%v)", st.Code(), code, err)
	}
	for _, d := range st.Details() {
		if info, ok := d.(*errdetails.ErrorInfo); ok && info.GetReason() == reason && info.GetDomain() == "area.engine" {
			return
		}
	}
	t.Fatalf("no ErrorInfo %q in %v", reason, st.Details())
}
