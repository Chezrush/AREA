package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
)

var versionTime = timestamppb.New(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC))

func (f *fakeWorkflows) ListVersions(ctx context.Context, in *workflowv1.ListVersionsRequest, _ ...grpc.CallOption) (*workflowv1.ListVersionsResponse, error) {
	if err := f.record(ctx, in); err != nil {
		return nil, err
	}
	return &workflowv1.ListVersionsResponse{
		Versions:   []*workflowv1.VersionSummary{{Id: "current", Version: 2, CreatedAt: versionTime, NodeCount: 4}},
		NextCursor: "next",
	}, nil
}

func (f *fakeWorkflows) GetVersionByNumber(ctx context.Context, in *workflowv1.GetVersionByNumberRequest, _ ...grpc.CallOption) (*workflowv1.GetVersionByNumberResponse, error) {
	if err := f.record(ctx, in); err != nil {
		return nil, err
	}
	return &workflowv1.GetVersionByNumberResponse{Version: &workflowv1.WorkflowVersion{
		Id: "old", WorkflowId: workflowID, Version: in.GetVersion(), CreatedAt: versionTime, Graph: storedGraph(),
	}}, nil
}

func (f *fakeWorkflows) RestoreVersion(ctx context.Context, in *workflowv1.RestoreVersionRequest, _ ...grpc.CallOption) (*workflowv1.RestoreVersionResponse, error) {
	if err := f.record(ctx, in); err != nil {
		return nil, err
	}
	return &workflowv1.RestoreVersionResponse{Workflow: f.workflow()}, nil
}

const versionsPath = "/v1/workflows/" + workflowID + "/versions"

func TestListWorkflowVersions(t *testing.T) {
	workflows := &fakeWorkflows{}
	res := workflowsCall(t, workflows, http.MethodGet, versionsPath+"?limit=2&cursor=c", "")
	const want = `{"items":[{"createdAt":"2026-12-14T09:00:00Z","nodeCount":4,"version":2}],"nextCursor":"next"}`
	if res.status != http.StatusOK || !sameJSON(t, res.body, want) {
		t.Errorf("status %d: %s, want %s", res.status, res.body, want)
	}
	wantRequest(t, workflows, &workflowv1.ListVersionsRequest{WorkflowId: workflowID, Limit: 2, Cursor: "c"})
}

func TestReadAndRestoreAVersion(t *testing.T) {
	workflows := &fakeWorkflows{}
	res := workflowsCall(t, workflows, http.MethodGet, versionsPath+"/1", "")
	want := `{"version":1,"createdAt":"2026-12-14T09:00:00Z","graph":` + graphJSON + `}`
	if res.status != http.StatusOK || !sameJSON(t, res.body, want) {
		t.Errorf("status %d: %s, want %s", res.status, res.body, want)
	}
	wantRequest(t, workflows, &workflowv1.GetVersionByNumberRequest{WorkflowId: workflowID, Version: 1})

	res = workflowsCall(t, workflows, http.MethodPost, versionsPath+"/1/restore", "")
	if res.status != http.StatusOK {
		t.Fatalf("status %d: %s", res.status, res.body)
	}
	wantRequest(t, workflows, &workflowv1.RestoreVersionRequest{WorkflowId: workflowID, Version: 1})
	wantGraph(t, res.body)
}

func TestAMalformedVersionNumberIsRefused(t *testing.T) {
	for _, number := range []string{"0", "-1", "one", "2147483648"} {
		workflows := &fakeWorkflows{}
		assertProblem(t, workflowsCall(t, workflows, http.MethodGet, versionsPath+"/"+number, ""), http.StatusBadRequest, "request.invalid")
		if workflows.request != nil {
			t.Errorf("version %s reached workflow", number)
		}
	}
}

func sameJSON(t *testing.T, got []byte, want string) bool {
	t.Helper()
	var decoded [2]any
	for i, text := range [][]byte{got, []byte(want)} {
		if err := json.Unmarshal(text, &decoded[i]); err != nil {
			t.Fatal(err)
		}
	}
	return cmp.Equal(decoded[0], decoded[1])
}
