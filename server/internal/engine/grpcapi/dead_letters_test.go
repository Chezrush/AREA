package grpcapi_test

import (
	"context"
	"log/slog"
	"testing"
	"uuid"

	"google.golang.org/grpc/codes"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	"github.com/Chezrush/AREA/server/internal/engine/grpcapi"
	"github.com/Chezrush/AREA/server/internal/engine/runs"
	"github.com/Chezrush/AREA/server/internal/engine/store/storetest"
	"github.com/Chezrush/AREA/server/internal/platform/authtoken"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
)

func TestDeadLetters(t *testing.T) {
	ctx := context.Background()
	pool := storetest.NewPool(t)
	srv := grpcapi.New(nil, nil, runs.New(pool, clock.System{}), slog.New(slog.DiscardHandler))
	user, run, letter := uuid.NewV7(), uuid.NewV7(), uuid.NewV7()
	for _, statement := range []string{
		`INSERT INTO hooks (id, workflow_id, revision, user_id, workflow_version_id, trigger_node_id, provider_id, trigger_id, connection_id, enabled, poll_interval, next_poll_at)
SELECT $1::uuid, $1, 1, $2::uuid, $1, 'trigger', 'github', 'new_issue', $3::uuid, true, interval '1 minute', now()`,
		`INSERT INTO hook_events (id, hook_id, external_id, occurred_at) SELECT $1::uuid, $1, 'e', now() WHERE $2::uuid <> $3::uuid`,
		`INSERT INTO runs (id, workflow_id, workflow_version_id, user_id, hook_event_id) SELECT $1::uuid, $1, $1, $2::uuid, $1 WHERE $3::uuid IS NOT NULL`,
		`INSERT INTO run_steps (id, run_id, node_id, status, attempt, inputs, error_code, provider_status)
SELECT $1::uuid, $1, '2', 'failed', 3, '{"text": "Bug"}', 'provider.unavailable', 503 WHERE $2::uuid <> $3::uuid`,
		`INSERT INTO dead_letters (id, run_id, user_id, node_id, created_at) VALUES ($3, $1, $2, '2', now())`,
	} {
		if _, err := pool.Exec(ctx, statement, run.String(), user.String(), letter.String()); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}
	mine, stranger := authtoken.WithUser(ctx, user.String()), authtoken.WithUser(ctx, uuid.NewV7().String())

	list, err := srv.ListDeadLetters(mine, &enginev1.ListDeadLettersRequest{})
	if err != nil || len(list.GetDeadLetters()) != 1 || list.GetNextCursor() != "" {
		t.Fatalf("ListDeadLetters() = %v, %v", list, err)
	}
	if d := list.GetDeadLetters()[0]; d.GetId() != letter.String() || d.GetInputs() != nil {
		t.Errorf("listed %v", d)
	}
	got, err := srv.GetDeadLetter(mine, &enginev1.GetDeadLetterRequest{DeadLetterId: letter.String()})
	if err != nil {
		t.Fatal(err)
	}
	if d := got.GetDeadLetter(); d.GetRunId() != run.String() || d.GetWorkflowId() != run.String() || d.GetWorkflowVersionId() != run.String() ||
		d.GetNodeId() != "2" || d.GetAttempts() != 3 || d.GetErrorCode() != "provider.unavailable" ||
		d.GetFailure().GetProviderStatus() != 503 || d.GetInputs().AsMap()["text"] != "Bug" || d.GetCreatedAt() == nil {
		t.Errorf("GetDeadLetter() = %v", d)
	}
	if others, err := srv.ListDeadLetters(stranger, &enginev1.ListDeadLettersRequest{}); err != nil || len(others.GetDeadLetters()) != 0 {
		t.Errorf("another user's ListDeadLetters() = %v, %v", others, err)
	}

	listing := func(ctx context.Context, req *enginev1.ListDeadLettersRequest) error {
		_, err := srv.ListDeadLetters(ctx, req)
		return err
	}
	getting := func(ctx context.Context, id string) error {
		_, err := srv.GetDeadLetter(ctx, &enginev1.GetDeadLetterRequest{DeadLetterId: id})
		return err
	}
	assertError(t, listing(ctx, &enginev1.ListDeadLettersRequest{}), codes.Unauthenticated, "auth.unauthenticated")
	assertError(t, listing(mine, &enginev1.ListDeadLettersRequest{Limit: 101}), codes.InvalidArgument, "request.invalid")
	assertError(t, listing(mine, &enginev1.ListDeadLettersRequest{Limit: -1}), codes.InvalidArgument, "request.invalid")
	assertError(t, listing(mine, &enginev1.ListDeadLettersRequest{Cursor: "x"}), codes.InvalidArgument, "request.invalid")
	assertError(t, getting(ctx, letter.String()), codes.Unauthenticated, "auth.unauthenticated")
	assertError(t, getting(mine, "x"), codes.NotFound, "dead_letter.not_found")
	assertError(t, getting(stranger, letter.String()), codes.NotFound, "dead_letter.not_found")
	pool.Close()
	assertError(t, listing(mine, &enginev1.ListDeadLettersRequest{}), codes.Unavailable, "engine.unavailable")
	assertError(t, getting(mine, letter.String()), codes.Unavailable, "engine.unavailable")
}
