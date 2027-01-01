package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/testing/protocmp"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/google/go-cmp/cmp"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	"github.com/Chezrush/AREA/server/internal/gateway/httpapi"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

const (
	runID      = "0198c0de-0000-7000-8000-0000000000b1"
	replayID   = "0198c0de-0000-7000-8000-0000000000b2"
	oldVersion = "0198c0de-0000-7000-8000-0000000000c1"
)

// fakeRuns answers the runs it holds and records the last request.
type fakeRuns struct {
	request proto.Message
	user    string
	runs    []*enginev1.Run
	stats   *enginev1.GetRunStatsResponse
	counts  *enginev1.CountRunsResponse
	letters []*enginev1.DeadLetter
	reviews []*enginev1.Review
	// startedRun is the run of a key already used.
	startedRun string
	// replayErr refuses the replay of a run that can be read.
	replayErr error
	next      string
	err       error
}

func (f *fakeRuns) ListRuns(ctx context.Context, in *enginev1.ListRunsRequest, _ ...grpc.CallOption) (*enginev1.ListRunsResponse, error) {
	f.request, f.user = in, userOf(ctx)
	if f.err != nil {
		return nil, f.err
	}
	return &enginev1.ListRunsResponse{Runs: f.runs, NextCursor: f.next}, nil
}

func (f *fakeRuns) CountRuns(ctx context.Context, in *enginev1.CountRunsRequest, _ ...grpc.CallOption) (*enginev1.CountRunsResponse, error) {
	f.request, f.user = in, userOf(ctx)
	if f.err != nil {
		return nil, f.err
	}
	return f.counts, nil
}

func (f *fakeRuns) StartRun(ctx context.Context, in *enginev1.StartRunRequest, _ ...grpc.CallOption) (*enginev1.StartRunResponse, error) {
	f.request, f.user = in, userOf(ctx)
	if f.err != nil {
		return nil, f.err
	}
	return &enginev1.StartRunResponse{RunId: runID}, nil
}

func (f *fakeRuns) FindStartedRun(ctx context.Context, in *enginev1.FindStartedRunRequest, _ ...grpc.CallOption) (*enginev1.FindStartedRunResponse, error) {
	f.request, f.user = in, userOf(ctx)
	if f.err != nil {
		return nil, f.err
	}
	return &enginev1.FindStartedRunResponse{RunId: f.startedRun}, nil
}

func (f *fakeRuns) GetRun(ctx context.Context, in *enginev1.GetRunRequest, _ ...grpc.CallOption) (*enginev1.GetRunResponse, error) {
	f.request, f.user = in, userOf(ctx)
	if f.err != nil {
		return nil, f.err
	}
	return &enginev1.GetRunResponse{Run: f.runs[0]}, nil
}

func (f *fakeRuns) ReplayRun(ctx context.Context, in *enginev1.ReplayRunRequest, _ ...grpc.CallOption) (*enginev1.ReplayRunResponse, error) {
	f.request, f.user = in, userOf(ctx)
	if f.err != nil {
		return nil, f.err
	}
	if f.replayErr != nil {
		return nil, f.replayErr
	}
	return &enginev1.ReplayRunResponse{RunId: replayID}, nil
}

func (f *fakeRuns) ListDeadLetters(ctx context.Context, in *enginev1.ListDeadLettersRequest, _ ...grpc.CallOption) (*enginev1.ListDeadLettersResponse, error) {
	f.request, f.user = in, userOf(ctx)
	if f.err != nil {
		return nil, f.err
	}
	return &enginev1.ListDeadLettersResponse{DeadLetters: f.letters, NextCursor: f.next}, nil
}

func (f *fakeRuns) GetDeadLetter(ctx context.Context, in *enginev1.GetDeadLetterRequest, _ ...grpc.CallOption) (*enginev1.GetDeadLetterResponse, error) {
	f.request, f.user = in, userOf(ctx)
	if f.err != nil {
		return nil, f.err
	}
	return &enginev1.GetDeadLetterResponse{DeadLetter: f.letters[0]}, nil
}

func (f *fakeRuns) ListReviews(ctx context.Context, in *enginev1.ListReviewsRequest, _ ...grpc.CallOption) (*enginev1.ListReviewsResponse, error) {
	f.request, f.user = in, userOf(ctx)
	if f.err != nil {
		return nil, f.err
	}
	return &enginev1.ListReviewsResponse{Reviews: f.reviews, NextCursor: f.next}, nil
}

func (f *fakeRuns) GetReview(ctx context.Context, in *enginev1.GetReviewRequest, _ ...grpc.CallOption) (*enginev1.GetReviewResponse, error) {
	f.request, f.user = in, userOf(ctx)
	if f.err != nil {
		return nil, f.err
	}
	return &enginev1.GetReviewResponse{Review: f.reviews[0]}, nil
}

func (f *fakeRuns) DecideReview(ctx context.Context, in *enginev1.DecideReviewRequest, _ ...grpc.CallOption) (*enginev1.DecideReviewResponse, error) {
	f.request, f.user = in, userOf(ctx)
	if f.err != nil {
		return nil, f.err
	}
	return &enginev1.DecideReviewResponse{Review: f.reviews[0]}, nil
}

func (f *fakeRuns) GetRunStats(ctx context.Context, in *enginev1.GetRunStatsRequest, _ ...grpc.CallOption) (*enginev1.GetRunStatsResponse, error) {
	f.request, f.user = in, userOf(ctx)
	if f.err != nil {
		return nil, f.err
	}
	return f.stats, nil
}

func aRun(versionID string) *enginev1.Run {
	at := timestamppb.New(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC))
	return &enginev1.Run{
		Id: runID, WorkflowId: workflowID, WorkflowVersionId: versionID,
		Status: enginev1.RunStatus_RUN_STATUS_SUCCEEDED, CreatedAt: at, StartedAt: at, FinishedAt: at,
	}
}

func runsCall(t *testing.T, workflows *fakeWorkflows, runs *fakeRuns, path string) response {
	t.Helper()
	req := signedInRequest(t, path)
	identity := &fakeIdentity{live: map[string]bool{"live": true}}
	server := httpapi.NewServer(fakeChecker{}, identity, time.Second, fakeConnector{}, time.Second, workflows, time.Second, runs, time.Second, oauthSettings, noLimits())
	return serveRequest(t, loadContract(t), server, req)
}

const runsPath = "/v1/workflows/" + workflowID + "/runs"

func TestListRunsNamesTheVersionAndTheFailedNode(t *testing.T) {
	failed := aRun(oldVersion)
	failed.Status, failed.FailedNodeId, failed.ErrorCode = enginev1.RunStatus_RUN_STATUS_FAILED, "2", "provider.rejected"
	runs := &fakeRuns{runs: []*enginev1.Run{aRun("current"), failed, failed}, next: "after"}
	workflows := &fakeWorkflows{versions: map[string]int32{"current": 2, oldVersion: 1}}

	res := runsCall(t, workflows, runs, runsPath+"?limit=3&cursor=before")

	if res.status != http.StatusOK {
		t.Fatalf("status %d: %s", res.status, res.body)
	}
	var page httpapi.RunPage
	if err := json.Unmarshal(res.body, &page); err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 3 || page.NextCursor == nil || *page.NextCursor != "after" {
		t.Fatalf("page = %s", res.body)
	}
	if first := page.Items[0]; first.WorkflowVersion != 2 || first.FailedNodeId != nil || first.ErrorCode != nil || first.Steps != nil {
		t.Errorf("run of the current version = %s", res.body)
	}
	if second := page.Items[1]; second.WorkflowVersion != 1 || second.Status != httpapi.RunStatusFailed ||
		second.FailedNodeId == nil || *second.FailedNodeId != "2" || *second.ErrorCode != "provider.rejected" {
		t.Errorf("failed run = %s", res.body)
	}
	// One call for the page, which names each version once.
	if diff := cmp.Diff([][]string{{"current", oldVersion}}, workflows.described); diff != "" {
		t.Errorf("versions read (-want +got):\n%s", diff)
	}
	want := &enginev1.ListRunsRequest{WorkflowId: workflowID, Limit: 3, Cursor: "before"}
	if diff := cmp.Diff(proto.Message(want), runs.request, protocmp.Transform()); diff != "" {
		t.Error(diff)
	}
	if runs.user == "" || workflows.describer != runs.user {
		t.Errorf("user of the calls: engine %q, version %q", runs.user, workflows.describer)
	}
}

func TestGetRunDescribesTheStepsReached(t *testing.T) {
	result, err := structpb.NewStruct(map[string]any{"result": false})
	if err != nil {
		t.Fatal(err)
	}
	run := aRun(oldVersion)
	run.Status, run.FailedNodeId, run.ErrorCode = enginev1.RunStatus_RUN_STATUS_FAILED, "2", "provider.rejected"
	run.Steps = []*enginev1.Step{
		{NodeId: "trigger", Status: enginev1.StepStatus_STEP_STATUS_SUCCEEDED, Attempt: 1},
		{NodeId: "c", Status: enginev1.StepStatus_STEP_STATUS_SUCCEEDED, Attempt: 1, Outputs: result},
		{NodeId: "d", Status: enginev1.StepStatus_STEP_STATUS_SKIPPED},
		{NodeId: "gone", Status: enginev1.StepStatus_STEP_STATUS_FAILED, Attempt: 1, ErrorCode: "step.node_not_found"},
		{NodeId: "2", Status: enginev1.StepStatus_STEP_STATUS_FAILED, Attempt: 3, ErrorCode: "provider.rejected", Inputs: result},
	}
	workflows := &fakeWorkflows{versions: map[string]int32{oldVersion: 1}}

	runs := &fakeRuns{runs: []*enginev1.Run{run}}
	res := runsCall(t, workflows, runs, "/v1/runs/"+runID)

	if runs.user == "" || workflows.describer != runs.user {
		t.Errorf("user of the calls: engine %q, version %q", runs.user, workflows.describer)
	}
	if res.status != http.StatusOK {
		t.Fatalf("status %d: %s", res.status, res.body)
	}
	var body httpapi.Run
	if err := json.Unmarshal(res.body, &body); err != nil {
		t.Fatal(err)
	}
	if body.Steps == nil || len(*body.Steps) != 3 {
		t.Fatalf("steps = %s", res.body)
	}
	trigger, condition, reaction := (*body.Steps)[0], (*body.Steps)[1], (*body.Steps)[2]
	if trigger.Kind != httpapi.RunStepKindTrigger || *trigger.ServiceId != "github" || *trigger.ComponentId != "new_issue" || trigger.Branch != nil {
		t.Errorf("trigger step = %s", res.body)
	}
	if condition.Kind != httpapi.RunStepKindCondition || condition.ServiceId != nil || condition.Branch == nil || *condition.Branch != httpapi.RunStepBranchFalse {
		t.Errorf("condition step = %s", res.body)
	}
	if reaction.Status != httpapi.RunStepStatusFailed || reaction.Attempts != 3 || *reaction.ErrorCode != "provider.rejected" || *reaction.ServiceId != "discord" {
		t.Errorf("reaction step = %s", res.body)
	}
	if (*condition.Outputs)["result"] != any(false) || (*reaction.Inputs)["result"] != any(false) {
		t.Errorf("inputs and outputs = %s", res.body)
	}
}

func TestGetQueuedRun(t *testing.T) {
	queued := aRun("v")
	queued.Status, queued.StartedAt, queued.FinishedAt = enginev1.RunStatus_RUN_STATUS_QUEUED, nil, nil
	workflows := &fakeWorkflows{versions: map[string]int32{"v": 1}}

	res := runsCall(t, workflows, &fakeRuns{runs: []*enginev1.Run{queued}}, "/v1/runs/"+runID)

	var body httpapi.Run
	if err := json.Unmarshal(res.body, &body); err != nil {
		t.Fatal(err)
	}
	if res.status != http.StatusOK || body.Status != httpapi.RunStatusQueued || body.StartedAt != nil ||
		body.Steps == nil || len(*body.Steps) != 0 {
		t.Fatalf("status %d: %s", res.status, res.body)
	}
}

func TestRunRefusals(t *testing.T) {
	gone := apperr.ToGRPC("area.workflow", apperr.New(apperr.WorkflowNotFound, "no such workflow"))
	noRun := apperr.ToGRPC("area.engine", apperr.New(apperr.RunNotFound, "no such run"))
	down := apperr.ToGRPC("area.engine", apperr.New(apperr.EngineUnavailable, "retry later"))
	cursor := apperr.ToGRPC("area.engine", apperr.New(apperr.RequestInvalid, "cursor is invalid"))
	old := []*enginev1.Run{aRun(oldVersion)}
	tests := map[string]struct {
		workflows *fakeWorkflows
		runs      *fakeRuns
		path      string
		status    int
		code      string
	}{
		"runs of another user's workflow": {&fakeWorkflows{err: gone}, &fakeRuns{}, runsPath, http.StatusNotFound, "workflow.not_found"},
		"another user's run":              {&fakeWorkflows{}, &fakeRuns{err: noRun}, "/v1/runs/" + runID, http.StatusNotFound, "run.not_found"},
		"run of a deleted workflow":       {&fakeWorkflows{}, &fakeRuns{runs: old}, "/v1/runs/" + runID, http.StatusNotFound, "run.not_found"},
		"workflow deleted meanwhile":      {&fakeWorkflows{}, &fakeRuns{runs: old}, runsPath, http.StatusNotFound, "workflow.not_found"},
		"run with workflow down":          {&fakeWorkflows{describeErr: down}, &fakeRuns{runs: old}, "/v1/runs/" + runID, http.StatusServiceUnavailable, "server.unavailable"},
		"cursor engine did not make":      {&fakeWorkflows{}, &fakeRuns{err: cursor}, runsPath + "?cursor=x", http.StatusBadRequest, "request.invalid"},
		"cursor that is not UTF-8":        {&fakeWorkflows{}, &fakeRuns{}, runsPath + "?cursor=%ff", http.StatusBadRequest, "request.invalid"},
		"list with engine down":           {&fakeWorkflows{}, &fakeRuns{err: down}, runsPath, http.StatusServiceUnavailable, "server.unavailable"},
		"run with engine down":            {&fakeWorkflows{}, &fakeRuns{err: down}, "/v1/runs/" + runID, http.StatusServiceUnavailable, "server.unavailable"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			res := runsCall(t, tt.workflows, tt.runs, tt.path)
			assertProblem(t, res, tt.status, tt.code)
			if tt.workflows.err != nil && tt.runs.request != nil {
				t.Error("engine was asked about a workflow that is not the caller's")
			}
		})
	}
}
