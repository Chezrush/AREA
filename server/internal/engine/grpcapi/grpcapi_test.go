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
	"github.com/Chezrush/AREA/server/internal/engine/ingest"
	"github.com/Chezrush/AREA/server/internal/engine/store/storetest"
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
	srv := grpcapi.New(ingest.New(pool, q), slog.New(slog.DiscardHandler))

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
