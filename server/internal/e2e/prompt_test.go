package e2e

import (
	"net/http"
	"strings"
	"testing"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// sorted announces the category that one version of a prompt gives to the title
// of a new issue.
func sorted(t *testing.T, version string) *workflowv1.Graph {
	t.Helper()
	return &workflowv1.Graph{
		Nodes: []*workflowv1.Node{
			{
				Id: "trigger", Kind: workflowv1.NodeKind_NODE_KIND_TRIGGER, ProviderId: "github", ComponentId: "new_issue",
				Params: params(t, map[string]any{"repository": "octo/repo"}),
			},
			{
				Id: "sort", Kind: workflowv1.NodeKind_NODE_KIND_REACTION, ProviderId: "ai", ComponentId: "classify",
				Params: params(t, map[string]any{
					"text": "{{ trigger.title }}", "prompt_name": "sort_messages", "prompt_version": version,
				}),
			},
			{
				Id: "announce", Kind: workflowv1.NodeKind_NODE_KIND_REACTION, ProviderId: "discord", ComponentId: "send_message",
				Params: params(t, map[string]any{"message": "{{ trigger.title }}: {{ node_sort.category }}"}),
			},
		},
		Edges: []*workflowv1.Edge{
			{From: "trigger", To: "sort", Branch: workflowv1.Branch_BRANCH_NEXT},
			{From: "sort", To: "announce", Branch: workflowv1.Branch_BRANCH_NEXT},
		},
	}
}

// Going back to an older prompt is a change of the workflow: the next run uses
// it while every service keeps running, and the runs already done keep theirs.
func TestAPromptVersionIsRolledBackOnTheNextRun(t *testing.T) {
	s := newStack(t, sorted(t, "v2"), nil)
	// Only v2 knows the French word for an outage.
	s.fake.open("Le site est en panne")
	s.finishedRuns(t, 1)

	if _, err := s.workflows.Update(s.ctx, &workflowv1.UpdateRequest{WorkflowId: s.workflowID, Name: "Under test", Graph: sorted(t, "v1")}); err != nil {
		t.Fatalf("go back to v1: %v", err)
	}
	s.fake.open("Le serveur est en panne")
	runs := s.finishedRuns(t, 2)

	for title, want := range map[string]struct{ version, category string }{
		"Le site est en panne":    {"v2", "urgent"},
		"Le serveur est en panne": {"v1", "other"},
	} {
		step := stepOf(runs[title], "sort")
		inputs := step.GetInputs().GetFields()
		if name, version := inputs["prompt_name"].GetStringValue(), inputs["prompt_version"].GetStringValue(); name != "sort_messages" || version != want.version {
			t.Errorf("%q: the run shows the prompt %q %q, want sort_messages %s", title, name, version, want.version)
		}
		if got := step.GetOutputs().GetFields()["category"].GetStringValue(); got != want.category {
			t.Errorf("%q: category %q, want %q", title, got, want.category)
		}
		if posts := strings.Join(s.fake.received("POST /api/webhooks/"), "\n"); !strings.Contains(posts, title+": "+want.category) {
			t.Errorf("Discord messages: %q, want %q as %s", posts, title, want.category)
		}
	}

	_, err := s.workflows.Update(s.ctx, &workflowv1.UpdateRequest{WorkflowId: s.workflowID, Name: "Under test", Graph: sorted(t, "v99")})
	if err == nil {
		t.Fatal("a version that does not exist was saved")
	}
	refused := apperr.From(err)
	if refused.Code.HTTP() != http.StatusUnprocessableEntity || len(refused.Fields) != 1 {
		t.Fatalf("refusal: %v with fields %v, want a 422 with one field", refused, refused.Fields)
	}
	field := refused.Fields[0]
	if field.Pointer != "/graph/nodes/1/params/prompt_version" || field.Code != apperr.WorkflowInvalidParam {
		t.Errorf("refused field: %+v, want prompt_version of the node sort", field)
	}
}

func stepOf(r *enginev1.Run, nodeID string) *enginev1.Step {
	for _, s := range r.GetSteps() {
		if s.GetNodeId() == nodeID {
			return s
		}
	}
	return nil
}
