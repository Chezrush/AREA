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
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	"github.com/Chezrush/AREA/server/internal/engine/grpcapi"
	"github.com/Chezrush/AREA/server/internal/engine/hooks"
	"github.com/Chezrush/AREA/server/internal/engine/ingest"
	"github.com/Chezrush/AREA/server/internal/engine/store/storetest"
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
	srv := grpcapi.New(ingest.New(pool, q), hooks.New(pool, clock.System{}, time.Minute), slog.New(slog.DiscardHandler))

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
	srv := grpcapi.New(nil, hooks.New(pool, clock.System{}, time.Minute), slog.New(slog.DiscardHandler))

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
