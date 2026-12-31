package httpapi_test

import (
	"net/http"
	"strings"
	"testing"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
)

const reviewJSON = `{"name":"a","graph":{"nodes":[{"id":"r","kind":"review","review":{"value":"{{ trigger.title }}","delayMinutes":5,"onTimeout":"rejected"}}],"edges":[]}}`

func reviewGraph(onTimeout workflowv1.ReviewTimeout) *workflowv1.Graph {
	return &workflowv1.Graph{Nodes: []*workflowv1.Node{{Id: "r", Kind: workflowv1.NodeKind_NODE_KIND_REVIEW, Review: &workflowv1.ReviewSettings{
		Value: "{{ trigger.title }}", DelayMinutes: 5, OnTimeout: onTimeout,
	}}}}
}

func TestEveryReviewTimeoutIsTranslatedBothWays(t *testing.T) {
	for number, name := range workflowv1.ReviewTimeout_name {
		if number == 0 {
			continue
		}
		graph := reviewGraph(workflowv1.ReviewTimeout(number))
		field := `"onTimeout":"` + strings.ToLower(strings.TrimPrefix(name, "REVIEW_TIMEOUT_")) + `"`
		workflows := &fakeWorkflows{graph: graph}
		res := workflowsCall(t, workflows, http.MethodPost, "/v1/workflows", strings.Replace(reviewJSON, `"onTimeout":"rejected"`, field, 1))
		if res.status != http.StatusCreated || !strings.Contains(string(res.body), field) || !strings.Contains(string(res.body), `"delayMinutes":5`) {
			t.Fatalf("%s: status %d: %s", name, res.status, res.body)
		}
		wantRequest(t, workflows, &workflowv1.CreateRequest{Name: "a", Graph: graph})
	}
}

func TestAReviewExpiresByDefault(t *testing.T) {
	graph := reviewGraph(workflowv1.ReviewTimeout_REVIEW_TIMEOUT_EXPIRED)
	workflows := &fakeWorkflows{graph: graph}
	res := workflowsCall(t, workflows, http.MethodPost, "/v1/workflows", strings.Replace(reviewJSON, `,"onTimeout":"rejected"`, "", 1))
	if res.status != http.StatusCreated {
		t.Fatalf("status %d: %s", res.status, res.body)
	}
	wantRequest(t, workflows, &workflowv1.CreateRequest{Name: "a", Graph: graph})
}

func TestARefusedReviewNamesItsField(t *testing.T) {
	for field, body := range map[string]string{
		"delayMinutes": strings.Replace(reviewJSON, `"delayMinutes":5`, `"delayMinutes":0`, 1),
		"onTimeout":    strings.Replace(reviewJSON, `"rejected"`, `"later"`, 1),
	} {
		res := workflowsCall(t, &fakeWorkflows{}, http.MethodPost, "/v1/workflows", body)
		assertProblem(t, res, http.StatusUnprocessableEntity, "request.validation_failed")
		if !strings.Contains(string(res.body), `"/graph/nodes/0/review/`+field+`"`) {
			t.Errorf("%s is not named: %s", field, res.body)
		}
	}
}

func TestARunShowsItsReviewStep(t *testing.T) {
	run := aRun(oldVersion)
	run.Steps = []*enginev1.Step{{NodeId: "r", Status: enginev1.StepStatus_STEP_STATUS_RUNNING, Attempt: 1}}
	workflows := &fakeWorkflows{
		versions: map[string]int32{oldVersion: 1},
		nodes:    []*workflowv1.NodeDescription{{Id: "r", Kind: workflowv1.NodeKind_NODE_KIND_REVIEW}},
	}
	res := runsCall(t, workflows, &fakeRuns{runs: []*enginev1.Run{run}}, "/v1/runs/"+runID)
	if res.status != http.StatusOK || !strings.Contains(string(res.body), `"kind":"review"`) {
		t.Errorf("status %d: %s", res.status, res.body)
	}
}
