package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// exported is a file as workflow writes it.
const exported = "../../workflow/app/portable/testdata/triage.area.json"

// fakeFiles records the requests and answers the errors of the workflows it is given.
type fakeFiles struct{ *fakeWorkflows }

func (f fakeFiles) Export(ctx context.Context, in *workflowv1.ExportRequest, _ ...grpc.CallOption) (*workflowv1.ExportResponse, error) {
	if err := f.record(ctx, in); err != nil {
		return nil, err
	}
	content, err := os.ReadFile(exported)
	return &workflowv1.ExportResponse{Content: content, FileName: "étape-1.area.json"}, err
}

// Import answers the preview of a dry run, or a workflow.
func (f fakeFiles) Import(ctx context.Context, in *workflowv1.ImportRequest, _ ...grpc.CallOption) (*workflowv1.ImportResponse, error) {
	if err := f.record(ctx, in); err != nil {
		return nil, err
	}
	if !in.GetDryRun() {
		return &workflowv1.ImportResponse{Result: &workflowv1.ImportResponse_Workflow{Workflow: f.workflow()}}, nil
	}
	return &workflowv1.ImportResponse{Result: &workflowv1.ImportResponse_Preview{Preview: &workflowv1.ImportPreview{
		Name: "Bug triage", Description: "Tell the team",
		Services: []*workflowv1.ServiceRequirement{
			{ProviderId: "github", State: workflowv1.ServiceState_SERVICE_STATE_CONNECTED, AccountLabel: "ada"},
			{ProviderId: "discord", State: workflowv1.ServiceState_SERVICE_STATE_MISSING},
		},
		Settings: []*workflowv1.WorkflowSetting{{
			NodeId: "trigger", Param: "repository", Required: true, Label: &workflowv1.WorkflowText{En: "Repository", Fr: "Dépôt"},
		}},
		PersonalParams: []*workflowv1.FilledParam{{
			NodeId: "comment", Param: "repository", Value: "{{ trigger.repository }}", Label: &workflowv1.WorkflowText{En: "Repository", Fr: "Dépôt"},
		}},
	}}}, nil
}

func TestImportWorkflowSendsTheFileUntouched(t *testing.T) {
	workflows := &fakeWorkflows{}
	// The spaces and the unknown field are for workflow to judge.
	const file = `{ "formatVersion": 7,  "later": 1.0 }`
	res := workflowsCall(t, workflows, http.MethodPost, "/v1/workflows/import",
		`{"file":`+file+`,"params":{"trigger":{"repository":"octo/repo"}},"name":"Mine","enabled":true}`)
	if res.status != http.StatusCreated || res.header.Get("Location") != workflowID {
		t.Fatalf("status %d, headers %v: %s", res.status, res.header, res.body)
	}
	params, err := structpb.NewStruct(map[string]any{"repository": "octo/repo"})
	if err != nil {
		t.Fatal(err)
	}
	wantRequest(t, workflows, &workflowv1.ImportRequest{
		Content: []byte(file), Params: map[string]*structpb.Struct{"trigger": params}, Name: "Mine", Enabled: true,
	})
}

// Encoded, each value of this body weighs several times its size.
func TestSettingsTooLargeForWorkflowAreRefused(t *testing.T) {
	workflows := &fakeWorkflows{}
	res := workflowsCall(t, workflows, http.MethodPost, "/v1/workflows/import",
		`{"file":{},"params":{"a":{"b":[`+strings.Repeat("1,", 400_000)+`1]}}}`)
	if res.status != http.StatusBadRequest || workflows.request != nil {
		t.Errorf("status %d: %s", res.status, res.body)
	}
}

func TestADryRunIsNotACreation(t *testing.T) {
	res := workflowsCall(t, &fakeWorkflows{}, http.MethodPost, "/v1/workflows/import", `{"file":{},"dryRun":true}`)
	want := `{"description":"Tell the team","name":"Bug triage","personalParams":[` +
		`{"label":{"en":"Repository","fr":"Dépôt"},"nodeId":"comment","param":"repository","value":"{{ trigger.repository }}"}],"requiredServices":[` +
		`{"accountLabel":"ada","serviceId":"github","state":"connected"},{"serviceId":"discord","state":"missing"}],` +
		`"settings":[{"label":{"en":"Repository","fr":"Dépôt"},"nodeId":"trigger","param":"repository","required":true}]}`
	if got := strings.TrimSpace(string(res.body)); res.status != http.StatusOK || got != want {
		t.Errorf("status %d: %s", res.status, got)
	}
}

func TestTheServicesToConnectAreNamed(t *testing.T) {
	st, err := status.Convert(apperr.ToGRPC("area.workflow", apperr.New(apperr.ImportServiceMissing, "Some services are not connected."))).
		WithDetails(&workflowv1.MissingServices{Services: []*workflowv1.MissingService{{
			ProviderId: "discord",
			Violation:  &workflowv1.Violation{Field: "/file/graph/nodes/1/serviceId", Code: "import.service_missing", Message: "Connect it.", NodeId: "tell"},
		}}})
	if err != nil {
		t.Fatal(err)
	}
	res := workflowsCall(t, &fakeWorkflows{err: st.Err()}, http.MethodPost, "/v1/workflows/import", `{"file":{}}`)
	var problem apperr.Problem
	if err := json.Unmarshal(res.body, &problem); err != nil {
		t.Fatal(err)
	}
	want := []apperr.FieldError{{
		Field: "/file/graph/nodes/1/serviceId", Code: apperr.ImportServiceMissing, Message: "Connect it.", NodeID: "tell", ServiceID: "discord",
	}}
	if res.status != http.StatusUnprocessableEntity || problem.Code != apperr.ImportServiceMissing || !slices.Equal(problem.Errors, want) {
		t.Errorf("status %d: %s", res.status, res.body)
	}
}

func TestExportWorkflowSendsTheFileUntouched(t *testing.T) {
	workflows := &fakeWorkflows{}
	res := workflowsCall(t, workflows, http.MethodGet, "/v1/workflows/"+workflowID+"/export", "")
	want, err := os.ReadFile(exported)
	if err != nil {
		t.Fatal(err)
	}
	if res.status != http.StatusOK || !bytes.Equal(res.body, want) {
		t.Fatalf("status %d: %s", res.status, res.body)
	}
	if got := res.header.Get("Content-Disposition"); got != "attachment; filename*=utf-8''%C3%A9tape-1.area.json" {
		t.Errorf("Content-Disposition = %q", got)
	}
	wantRequest(t, workflows, &workflowv1.ExportRequest{WorkflowId: workflowID})
}
