package e2e

import (
	"encoding/json"
	"net/http"
	"testing"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/gateway/httpapi"
)

// reviewed composes a constant text, has it reviewed, then sends it.
func reviewed(t *testing.T) *workflowv1.Graph {
	t.Helper()
	return &workflowv1.Graph{
		Nodes: []*workflowv1.Node{
			{
				Id: "trigger", Kind: workflowv1.NodeKind_NODE_KIND_TRIGGER, ProviderId: "github", ComponentId: "new_issue",
				Params: params(t, map[string]any{"repository": "octo/repo"}),
			},
			{
				Id: "draft", Kind: workflowv1.NodeKind_NODE_KIND_REACTION, ProviderId: "text", ComponentId: "compose",
				Params: params(t, map[string]any{"text": "Draft reply"}),
			},
			{Id: "check", Kind: workflowv1.NodeKind_NODE_KIND_REVIEW, Review: &workflowv1.ReviewSettings{
				Value: "{{ node_draft.value }}", DelayMinutes: 60, OnTimeout: workflowv1.ReviewTimeout_REVIEW_TIMEOUT_EXPIRED,
			}},
			{
				Id: "announce", Kind: workflowv1.NodeKind_NODE_KIND_REACTION, ProviderId: "discord", ComponentId: "send_message",
				Params: params(t, map[string]any{"message": "{{ node_check.value }}"}),
			},
		},
		Edges: []*workflowv1.Edge{
			{From: "trigger", To: "draft", Branch: workflowv1.Branch_BRANCH_NEXT},
			{From: "draft", To: "check", Branch: workflowv1.Branch_BRANCH_NEXT},
			{From: "check", To: "announce", Branch: workflowv1.Branch_BRANCH_NEXT},
		},
	}
}

// The run waits in the database, not in a worker: it is still there, and still
// stopped at the review, once the worker has been replaced.
func TestASuspendedRunSurvivesARestart(t *testing.T) {
	s := newStack(t, reviewed(t), nil)
	suspended := func(id string) func() bool {
		return func() bool { return s.run(t, id).GetStatus() == enginev1.RunStatus_RUN_STATUS_SUSPENDED }
	}

	first := s.startRun(t, map[string]any{"title": "first", "issue_number": "7", "repository": "octo/repo"})
	waitFor(t, "the run to be suspended", suspended(first))
	s.worker.stop()
	s.worker.start()
	// The new worker does its work: a later run reaches its review.
	second := s.startRun(t, map[string]any{"title": "second", "issue_number": "8", "repository": "octo/repo"})
	waitFor(t, "a later run to be suspended", suspended(second))

	rec := s.call(t, http.MethodGet, "/v1/runs/"+first, nil)
	var run httpapi.Run
	if err := json.Unmarshal(rec.Body.Bytes(), &run); err != nil || rec.Code != http.StatusOK || run.Steps == nil {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	if run.Status != httpapi.RunStatusSuspended || run.FinishedAt != nil {
		t.Errorf("run = %s, finished at %v, want suspended", run.Status, run.FinishedAt)
	}
	if got := statuses(s.run(t, first)); got != "trigger=succeeded draft=succeeded check=running" {
		t.Errorf("steps: %s", got)
	}
	if last := (*run.Steps)[len(*run.Steps)-1]; last.Inputs == nil || (*last.Inputs)["value"] != "Draft reply" {
		t.Errorf("review step = %+v, want the value to review", last)
	}
	// The user finds it by its deadline, with the value and the step that would receive it.
	rec = s.call(t, http.MethodGet, "/v1/reviews?status=pending", nil)
	var waiting httpapi.ReviewPage
	if err := json.Unmarshal(rec.Body.Bytes(), &waiting); err != nil || rec.Code != http.StatusOK || len(waiting.Items) != 2 {
		t.Fatalf("status %d: %s, want the reviews of both runs", rec.Code, rec.Body)
	}
	review := waiting.Items[0]
	if review.RunId.String() != first || review.Value != "Draft reply" || review.WorkflowName == nil ||
		review.Next == nil || review.Next.ServiceId == nil || *review.Next.ServiceId != "discord" {
		t.Errorf("first review = %s", rec.Body)
	}
	if posts := s.fake.received("POST /api/webhooks/"); len(posts) != 0 {
		t.Errorf("messages sent without an answer: %q", posts)
	}
}
