package e2e

import (
	"net/http"
	"strings"
	"testing"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// composed announces two texts composed without any account: a constant and one
// that holds summary. A third one is the body of the issue, which is empty.
func composed(t *testing.T, summary string) *workflowv1.Graph {
	t.Helper()
	compose := func(id, text string) *workflowv1.Node {
		return &workflowv1.Node{
			Id: id, Kind: workflowv1.NodeKind_NODE_KIND_REACTION, ProviderId: "text", ComponentId: "compose",
			Params: params(t, map[string]any{"text": text}),
		}
	}
	return &workflowv1.Graph{
		Nodes: []*workflowv1.Node{
			{
				Id: "trigger", Kind: workflowv1.NodeKind_NODE_KIND_TRIGGER, ProviderId: "github", ComponentId: "new_issue",
				Params: params(t, map[string]any{"repository": "octo/repo"}),
			},
			compose("draft", "Draft reply"),
			compose("summary", summary),
			compose("body", "{{ trigger.body }}"),
			{
				Id: "announce", Kind: workflowv1.NodeKind_NODE_KIND_REACTION, ProviderId: "discord", ComponentId: "send_message",
				Params: params(t, map[string]any{"message": "{{ node_draft.value }} | {{ node_summary.value }}"}),
			},
		},
		Edges: []*workflowv1.Edge{
			{From: "trigger", To: "draft", Branch: workflowv1.Branch_BRANCH_NEXT},
			{From: "draft", To: "summary", Branch: workflowv1.Branch_BRANCH_NEXT},
			{From: "summary", To: "body", Branch: workflowv1.Branch_BRANCH_NEXT},
			{From: "body", To: "announce", Branch: workflowv1.Branch_BRANCH_NEXT},
		},
	}
}

func TestAComposedTextReachesTheNextSteps(t *testing.T) {
	s := newStack(t, composed(t, "About: {{ trigger.title }}"), nil)
	s.fake.open("Add a dark mode")

	run := s.finishedRuns(t, 1)["Add a dark mode"]
	if got := statuses(run); got != "trigger=succeeded draft=succeeded summary=succeeded body=succeeded announce=succeeded" {
		t.Errorf("steps: %s", got)
	}
	want := map[string]string{"draft": "Draft reply", "summary": "About: Add a dark mode", "body": ""}
	for _, step := range run.GetSteps() {
		if text, composes := want[step.GetNodeId()]; composes {
			if got := step.GetOutputs().GetFields()["value"].GetStringValue(); got != text {
				t.Errorf("value of %s: %q, want %q", step.GetNodeId(), got, text)
			}
		}
	}
	posts := s.fake.received("POST /api/webhooks/")
	if len(posts) != 1 || !strings.Contains(posts[0], "Draft reply | About: Add a dark mode") {
		t.Errorf("Discord messages: %q, want one with both texts", posts)
	}

	_, err := s.workflows.Create(s.ctx, &workflowv1.CreateRequest{Name: "Undeclared key", Graph: composed(t, "{{ trigger.unknown }}")})
	if err == nil {
		t.Fatal("a reference to an undeclared key was saved")
	}
	refused := apperr.From(err)
	if refused.Code.HTTP() != http.StatusUnprocessableEntity || len(refused.Fields) != 1 || refused.Fields[0].Code != apperr.WorkflowInvalidReference {
		t.Errorf("refusal: %v with fields %v, want one %s", refused, refused.Fields, apperr.WorkflowInvalidReference)
	}
}
