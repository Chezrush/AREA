package grpcapi_test

import (
	"context"
	"testing"
	"uuid"

	"google.golang.org/grpc/codes"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

func TestPrepareRunNamesTheCurrentVersion(t *testing.T) {
	e := newEnv(t)
	user := uuid.NewV7()
	w := e.create(t, user, "a", "")
	ask := &workflowv1.PrepareRunRequest{WorkflowId: w.GetId(), TriggerValues: params(t, map[string]any{"title": "Bug"})}

	ready, err := e.server.PrepareRun(as(user), ask)
	if err != nil || ready.GetWorkflowVersionId() != w.GetVersionId() || ready.GetTriggerNodeId() != w.GetGraph().GetNodes()[0].GetId() {
		t.Fatalf("PrepareRun() = %v, %v, want version %s", ready, err, w.GetVersionId())
	}

	_, err = e.server.PrepareRun(as(uuid.NewV7()), ask)
	wantStatus(t, err, codes.NotFound, "workflow.not_found")
	_, err = e.server.PrepareRun(context.Background(), ask)
	wantStatus(t, err, codes.Unauthenticated, "auth.unauthenticated")
	_, err = e.server.PrepareRun(as(user), &workflowv1.PrepareRunRequest{WorkflowId: "x"})
	wantStatus(t, err, codes.InvalidArgument, "request.invalid")

	_, err = e.server.PrepareRun(as(user), &workflowv1.PrepareRunRequest{WorkflowId: w.GetId(), TriggerValues: params(t, map[string]any{"nope": 1, "title": 2})})
	wantStatus(t, err, codes.InvalidArgument, "request.validation_failed")
	if fields := apperr.From(err).Fields; len(fields) != 2 || fields[0].Pointer != "/triggerValues/nope" || fields[1].Pointer != "/triggerValues/title" {
		t.Errorf("fields = %+v", fields)
	}

	if _, err := e.setEnabled(user, w.GetId(), false); err != nil {
		t.Fatal(err)
	}
	_, err = e.server.PrepareRun(as(user), ask)
	wantStatus(t, err, codes.FailedPrecondition, "workflow.disabled")
}
