package e2e

import (
	"testing"

	"google.golang.org/protobuf/types/known/structpb"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
)

// startRun runs the workflow on demand, with the two calls of gateway.
func (s *stack) startRun(t *testing.T, values map[string]any) string {
	t.Helper()
	outputs, err := structpb.NewStruct(values)
	if err != nil {
		t.Fatal(err)
	}
	ready, err := s.workflows.PrepareRun(s.ctx, &workflowv1.PrepareRunRequest{WorkflowId: s.workflowID, TriggerValues: outputs})
	if err != nil {
		t.Fatalf("prepare the run: %v", err)
	}
	started, err := s.engine.StartRun(s.ctx, &enginev1.StartRunRequest{
		WorkflowId: s.workflowID, WorkflowVersionId: ready.GetWorkflowVersionId(), TriggerNodeId: ready.GetTriggerNodeId(), TriggerOutputs: outputs,
	})
	if err != nil {
		t.Fatalf("start the run: %v", err)
	}
	return started.GetRunId()
}

func (s *stack) run(t *testing.T, id string) *enginev1.Run {
	t.Helper()
	res, err := s.engine.GetRun(s.ctx, &enginev1.GetRunRequest{RunId: id})
	if err != nil {
		t.Fatalf("get run %s: %v", id, err)
	}
	return res.GetRun()
}

// The request is answered while no worker runs: the run waits in the queue, and
// completes when a worker is back.
func TestARunOnDemandIsQueuedThenCompletes(t *testing.T) {
	s := newStack(t, bugTriage(t), nil)
	s.worker.stop()

	id := s.startRun(t, map[string]any{"title": "bug: asked for", "issue_number": "7", "repository": "octo/repo"})
	if run := s.run(t, id); run.GetStatus() != enginev1.RunStatus_RUN_STATUS_QUEUED || len(run.GetSteps()) != 0 {
		t.Fatalf("run without a worker: %s, steps %s", run.GetStatus(), statuses(run))
	}

	s.worker.start()
	waitFor(t, "the run to finish", func() bool { return s.run(t, id).GetFinishedAt() != nil })
	run := s.run(t, id)
	if got := statuses(run); got != "trigger=succeeded condition=succeeded announce=succeeded answer=succeeded" {
		t.Errorf("steps: %s (%s)", got, run.GetErrorCode())
	}
	if posts := s.fake.received("POST /api/webhooks/"); len(posts) != 1 {
		t.Errorf("Discord messages: %q, want one", posts)
	}
}
