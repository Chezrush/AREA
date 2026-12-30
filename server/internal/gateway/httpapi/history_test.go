package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/testing/protocmp"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/google/go-cmp/cmp"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	"github.com/Chezrush/AREA/server/internal/gateway/httpapi"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

const deletedVersion = "0198c0de-0000-7000-8000-0000000000c2"

func summaries(t *testing.T, res response) httpapi.RunSummaryPage {
	t.Helper()
	if res.status != http.StatusOK {
		t.Fatalf("status %d: %s", res.status, res.body)
	}
	var page httpapi.RunSummaryPage
	if err := json.Unmarshal(res.body, &page); err != nil {
		t.Fatal(err)
	}
	return page
}

func TestListAllRunsDescribesEachRun(t *testing.T) {
	failed, retrying, idle, orphan := aRun("current"), aRun(oldVersion), aRun("current"), aRun(deletedVersion)
	failed.Status, failed.FailedNodeId, failed.LastNodeId, failed.ErrorCode = enginev1.RunStatus_RUN_STATUS_FAILED, "2", "2", "provider.rejected"
	failed.FinishedAt = timestamppb.New(failed.GetCreatedAt().AsTime().Add(1500 * time.Millisecond))
	retrying.Status, retrying.FinishedAt, retrying.LastNodeId = enginev1.RunStatus_RUN_STATUS_RETRYING, nil, "2"
	retrying.NextRetryAt = timestamppb.New(retrying.GetCreatedAt().AsTime().Add(time.Minute))
	idle.LastNodeId = "c"
	runs := &fakeRuns{runs: []*enginev1.Run{failed, retrying, idle, orphan}, next: "after"}
	workflows := &fakeWorkflows{versions: map[string]int32{"current": 2, oldVersion: 1}}

	page := summaries(t, runsCall(t, workflows, runs, "/v1/runs"))

	if len(page.Items) != 4 || page.NextCursor == nil || *page.NextCursor != "after" {
		t.Fatalf("page = %+v", page)
	}
	first := page.Items[0]
	if *first.WorkflowName != "a" || *first.WorkflowVersion != 2 || *first.DurationMs != 1500 || *first.FailedNodeId != "2" ||
		*first.LastNodeId != "2" || *first.ErrorCode != "provider.rejected" || *first.NothingToDo || first.NextRetryAt != nil {
		t.Errorf("failed run = %+v", first)
	}
	branch, service, component := httpapi.RunNodeBranchFalse, "discord", "send"
	want := httpapi.RunNode{NodeId: "2", Kind: httpapi.RunNodeKindReaction, ServiceId: &service, ComponentId: &component, Branch: &branch}
	if nodes := *first.Nodes; len(nodes) != 4 || !cmp.Equal(want, nodes[3]) || nodes[0].Branch != nil || nodes[1].ServiceId != nil {
		t.Errorf("nodes = %+v", nodes)
	}
	if second := page.Items[1]; *second.WorkflowVersion != 1 || second.DurationMs != nil || !second.NextRetryAt.Equal(retrying.GetNextRetryAt().AsTime()) {
		t.Errorf("retrying run = %+v", second)
	}
	if third := page.Items[2]; !*third.NothingToDo {
		t.Errorf("run that stopped at its condition = %+v", third)
	}
	if last := page.Items[3]; last.WorkflowName != nil || last.WorkflowVersion != nil || last.Nodes != nil || last.NothingToDo != nil || *last.DurationMs != 0 {
		t.Errorf("run of a deleted workflow = %+v", last)
	}
	if diff := cmp.Diff([][]string{{"current", oldVersion, deletedVersion}}, workflows.described); diff != "" {
		t.Errorf("versions read (-want +got):\n%s", diff)
	}
	if runs.user == "" || workflows.describer != runs.user {
		t.Errorf("user of the calls: engine %q, workflow %q", runs.user, workflows.describer)
	}
}

// The history does not depend on workflow, down or slow.
func TestListAllRunsWithoutWorkflow(t *testing.T) {
	for name, workflows := range map[string]*fakeWorkflows{
		"down": {describeErr: apperr.ToGRPC("area.workflow", apperr.New(apperr.ServerUnavailable, "down"))},
		"slow": {hangs: true},
	} {
		t.Run(name, func(t *testing.T) {
			identity := &fakeIdentity{live: map[string]bool{"live": true}}
			runs := &fakeRuns{runs: []*enginev1.Run{aRun("current")}, next: "after"}
			server := httpapi.NewServer(fakeChecker{}, identity, time.Second, fakeConnector{}, time.Second, workflows, time.Second, runs, time.Minute, oauthSettings, noLimits())
			started := time.Now()
			page := summaries(t, serveRequest(t, loadContract(t), server, signedInRequest(t, "/v1/runs")))
			if waited := time.Since(started); waited > 10*time.Second {
				t.Errorf("answered after %s", waited)
			}
			if len(page.Items) != 1 || page.Items[0].Id.String() != runID || *page.NextCursor != "after" {
				t.Fatalf("page = %+v", page)
			}
			if run := page.Items[0]; run.WorkflowName != nil || run.WorkflowVersion != nil || run.Nodes != nil || run.NothingToDo != nil {
				t.Errorf("run = %+v", run)
			}
		})
	}
}

func TestRunFiltersReachEngine(t *testing.T) {
	from, to := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 12, 22, 23, 0, 0, 0, time.UTC)
	query := "q=" + url.QueryEscape(" Issue ") + "&workflowId=" + workflowID + "&from=2026-12-01T00:00:00Z&to=2026-12-23T00:00:00%2B01:00"
	found := []string{workflowID, oldVersion}
	for path, want := range map[string]proto.Message{
		"/v1/runs?status=failed&status=expired&group=review&limit=5&cursor=c&" + query: &enginev1.ListRunsRequest{
			WorkflowId: workflowID, WorkflowIds: found, From: timestamppb.New(from), To: timestamppb.New(to),
			Statuses: []enginev1.RunStatus{enginev1.RunStatus_RUN_STATUS_FAILED, enginev1.RunStatus_RUN_STATUS_EXPIRED},
			Group:    enginev1.RunGroup_RUN_GROUP_REVIEW, Limit: 5, Cursor: "c",
		},
		"/v1/runs/counts?" + query: &enginev1.CountRunsRequest{
			WorkflowId: workflowID, WorkflowIds: found, From: timestamppb.New(from), To: timestamppb.New(to),
		},
	} {
		runs, workflows := &fakeRuns{counts: &enginev1.CountRunsResponse{}}, &fakeWorkflows{found: found}
		if res := runsCall(t, workflows, runs, path); res.status != http.StatusOK {
			t.Fatalf("%s: status %d: %s", path, res.status, res.body)
		}
		if diff := cmp.Diff(want, runs.request, protocmp.Transform()); diff != "" {
			t.Errorf("%s (-want +got):\n%s", path, diff)
		}
		if workflows.searched != "Issue" || workflows.user != runs.user {
			t.Errorf("%s: searched %q for %q", path, workflows.searched, workflows.user)
		}
	}
}

func TestANameThatNoWorkflowHasListsNothing(t *testing.T) {
	for _, path := range []string{"/v1/runs?q=nothing", "/v1/runs/counts?q=nothing"} {
		runs := &fakeRuns{}
		res := runsCall(t, &fakeWorkflows{}, runs, path)
		if res.status != http.StatusOK || runs.request != nil {
			t.Errorf("%s: status %d, engine was asked %v", path, res.status, runs.request)
		}
	}
	if page := summaries(t, runsCall(t, &fakeWorkflows{}, &fakeRuns{}, "/v1/runs?q=nothing")); len(page.Items) != 0 || page.NextCursor != nil {
		t.Errorf("page = %+v", page)
	}
}

func TestCountRuns(t *testing.T) {
	runs := &fakeRuns{counts: &enginev1.CountRunsResponse{
		Total: 36, Queued: 1, Running: 2, Retrying: 3, Suspended: 4, Succeeded: 5, Failed: 6, Rejected: 7, Expired: 8, Attention: 9, Review: 19,
	}}
	res := runsCall(t, &fakeWorkflows{}, runs, "/v1/runs/counts")
	var got httpapi.RunCounts
	if err := json.Unmarshal(res.body, &got); err != nil {
		t.Fatal(err)
	}
	want := httpapi.RunCounts{
		Total: 36, Queued: 1, Running: 2, Retrying: 3, Suspended: 4, Succeeded: 5, Failed: 6, Rejected: 7, Expired: 8, Attention: 9, Review: 19,
	}
	if got != want {
		t.Errorf("counts = %+v", got)
	}
}
