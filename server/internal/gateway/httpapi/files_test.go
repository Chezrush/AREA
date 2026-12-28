package httpapi_test

import (
	"bytes"
	"context"
	"net/http"
	"os"
	"testing"

	"google.golang.org/grpc"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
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
