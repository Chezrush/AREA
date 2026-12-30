package httpapi_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/grpc/status"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// notConnected is the error of workflow for a service without a connection.
func notConnected(t *testing.T) error {
	t.Helper()
	st, err := status.Convert(apperr.ToGRPC("area.workflow", &apperr.Error{
		Code: apperr.WorkflowServiceNotConnected, Message: "Connect the services of the workflow to enable it.",
		Fields: []apperr.Field{{Pointer: "/enabled", Code: apperr.ConnectionNotFound}},
	})).WithDetails(&workflowv1.GraphViolations{Violations: []*workflowv1.Violation{
		{Field: "/enabled", Code: "connection.not_found", Message: "The service github is not connected.", NodeId: "trigger"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	return st.Err()
}

func TestAServiceToConnectIsNamed(t *testing.T) {
	res := workflowsCall(t, &fakeWorkflows{err: notConnected(t)}, http.MethodPatch, "/v1/workflows/"+workflowID, `{"enabled":true}`)
	assertProblem(t, res, http.StatusConflict, "workflow.service_not_connected")
	var problem struct {
		Errors []map[string]string `json:"errors"`
	}
	if err := json.Unmarshal(res.body, &problem); err != nil {
		t.Fatal(err)
	}
	want := []map[string]string{{
		"field": "/enabled", "code": "connection.not_found", "message": "The service github is not connected.", "nodeId": "trigger",
	}}
	if diff := cmp.Diff(want, problem.Errors); diff != "" {
		t.Errorf("errors (-want +got):\n%s", diff)
	}
}

func TestBlockersOfAWorkflow(t *testing.T) {
	for name, tc := range map[string]struct {
		blockers *workflowv1.Blockers
		want     any
	}{
		"unknown": {nil, nil},
		"none":    {&workflowv1.Blockers{}, []any{}},
		"two": {&workflowv1.Blockers{Items: []*workflowv1.Blocker{
			{ProviderId: "github", Reason: workflowv1.BlockerReason_BLOCKER_REASON_MISSING},
			{ProviderId: "discord", Reason: workflowv1.BlockerReason_BLOCKER_REASON_NEEDS_REAUTH},
		}}, []any{
			map[string]any{"serviceId": "github", "reason": "missing"},
			map[string]any{"serviceId": "discord", "reason": "needs_reauth"},
		}},
	} {
		t.Run(name, func(t *testing.T) {
			res := workflowsCall(t, &fakeWorkflows{blockers: tc.blockers}, http.MethodGet, "/v1/workflows/"+workflowID, "")
			var body map[string]any
			if err := json.Unmarshal(res.body, &body); err != nil || res.status != http.StatusOK {
				t.Fatalf("status %d: %s", res.status, res.body)
			}
			if diff := cmp.Diff(tc.want, body["blockers"]); diff != "" {
				t.Errorf("blockers (-want +got):\n%s", diff)
			}
		})
	}
}
