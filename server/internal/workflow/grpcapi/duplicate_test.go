package grpcapi_test

import (
	"strings"
	"testing"
	"uuid"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/grpc/codes"
	"google.golang.org/protobuf/testing/protocmp"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
)

func (e *env) duplicate(user uuid.UUID, id, key string) (*workflowv1.Workflow, error) {
	res, err := e.server.Duplicate(as(user), &workflowv1.DuplicateRequest{WorkflowId: id, IdempotencyKey: key})
	return res.GetWorkflow(), err
}

func TestACopyIsANewPausedWorkflow(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	description := "Tell the team"
	source := e.create(t, user, "a", "")
	res, err := e.server.Update(as(user), &workflowv1.UpdateRequest{WorkflowId: source.GetId(), Name: "b", Description: &description, Graph: graph(t, "b")})
	if err != nil {
		t.Fatal(err)
	}
	source = res.GetWorkflow()

	got, err := e.duplicate(user, source.GetId(), "")
	if err != nil {
		t.Fatal(err)
	}
	if got.GetId() == source.GetId() || got.GetVersionId() == source.GetVersionId() || got.GetVersion() != 1 || got.GetEnabled() ||
		got.GetName() != "b (copy)" || got.GetDescription() != description {
		t.Errorf("copy = %v", got)
	}
	if diff := cmp.Diff(source.GetGraph(), got.GetGraph(), protocmp.Transform()); diff != "" {
		t.Errorf("graph (-source +copy):\n%s", diff)
	}
	wantHook(t, e.engine.last(t), user, got, 1, false)
	for _, w := range []*workflowv1.Workflow{source, got} {
		if diff := cmp.Diff(w, e.get(t, user, w.GetId()), protocmp.Transform()); diff != "" {
			t.Errorf("stored %s (-want +got):\n%s", w.GetName(), diff)
		}
	}

	_, err = e.duplicate(uuid.NewV7(), source.GetId(), "")
	wantStatus(t, err, codes.NotFound, "workflow.not_found")
	e.service.LimitPerUser(2)
	_, err = e.duplicate(user, source.GetId(), "")
	wantStatus(t, err, codes.FailedPrecondition, "workflow.limit_reached")
}

func TestTheNameOfACopyIsCutBeforeItsSuffix(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	for name, want := range map[string]string{
		strings.Repeat("é", 93):  strings.Repeat("é", 93) + " (copy)",
		strings.Repeat("é", 100): strings.Repeat("é", 93) + " (copy)",
	} {
		got, err := e.duplicate(user, e.create(t, user, name, "").GetId(), "")
		if err != nil || got.GetName() != want {
			t.Errorf("copy of %q = %q, %v", name, got.GetName(), err)
		}
	}
}

func TestAKeyCopiesOnce(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	source, other := e.create(t, user, "a", "create"), e.create(t, user, "other", "")
	first, err := e.duplicate(user, source.GetId(), "copy")
	if err != nil {
		t.Fatal(err)
	}
	// Neither the workflow copied nor the copy has to stay as it was.
	if first, err = e.setEnabled(user, first.GetId(), true); err != nil {
		t.Fatal(err)
	}
	if err := e.delete(user, source.GetId()); err != nil {
		t.Fatal(err)
	}
	again, err := e.duplicate(user, source.GetId(), "copy")
	if diff := cmp.Diff(first, again, protocmp.Transform()); diff != "" || err != nil {
		t.Errorf("second call: %v (-first +got):\n%s", err, diff)
	}
	if n := e.count(t, "workflows"); n != 2 {
		t.Errorf("%d workflows, want the other one and the copy", n)
	}

	for _, key := range []string{"copy", "create"} {
		_, err = e.duplicate(user, other.GetId(), key)
		wantStatus(t, err, codes.FailedPrecondition, "idempotency.key_reused")
	}
	if err := e.delete(user, first.GetId()); err != nil {
		t.Fatal(err)
	}
	_, err = e.duplicate(user, source.GetId(), "copy")
	wantStatus(t, err, codes.NotFound, "workflow.not_found")
}
