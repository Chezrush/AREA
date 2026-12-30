package httpapi_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/testing/protocmp"
	"google.golang.org/protobuf/types/known/structpb"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	"github.com/Chezrush/AREA/server/internal/gateway/httpapi"
)

const deadLetterID = "0198c0de-0000-7000-8000-0000000000d1"

func aDeadLetter(version string) *enginev1.DeadLetter {
	return &enginev1.DeadLetter{
		Id: deadLetterID, RunId: runID, WorkflowId: workflowID, WorkflowVersionId: version, NodeId: "2",
		Attempts: 3, ErrorCode: "provider.unavailable", Failure: &enginev1.StepFailure{ProviderStatus: 503},
		CreatedAt: aRun(version).GetFinishedAt(),
	}
}

func TestDeadLettersNameTheirWorkflowAndNode(t *testing.T) {
	runs := &fakeRuns{letters: []*enginev1.DeadLetter{aDeadLetter("current"), aDeadLetter("current"), aDeadLetter(deletedVersion)}, next: "after"}
	workflows := &fakeWorkflows{versions: map[string]int32{"current": 2}}
	res := runsCall(t, workflows, runs, "/v1/dead-letters?limit=3&cursor=before&replayed=false")
	var page httpapi.DeadLetterPage
	if err := json.Unmarshal(res.body, &page); err != nil || res.status != http.StatusOK {
		t.Fatalf("status %d, %v: %s", res.status, err, res.body)
	}
	if len(page.Items) != 3 || page.NextCursor == nil || *page.NextCursor != "after" {
		t.Fatalf("page = %s", res.body)
	}
	first := page.Items[0]
	if first.RunId.String() != runID || *first.WorkflowVersion != 2 || first.WorkflowName == nil || first.NodeId != "2" || first.Node == nil || first.Node.NodeId != "2" ||
		first.Attempts != 3 || first.ErrorCode != "provider.unavailable" || *first.ErrorDetail.ProviderStatus != 503 || first.Inputs != nil {
		t.Errorf("dead letter = %s", res.body)
	}
	if last := page.Items[2]; last.WorkflowName != nil || last.WorkflowVersion != nil || last.Node != nil {
		t.Errorf("dead letter of a deleted workflow = %+v", last)
	}
	if diff := cmp.Diff([][]string{{"current", deletedVersion}}, workflows.described); diff != "" {
		t.Errorf("versions read (-want +got):\n%s", diff)
	}
	want := proto.Message(&enginev1.ListDeadLettersRequest{Limit: 3, Cursor: "before", Replayed: new(bool)})
	if diff := cmp.Diff(want, runs.request, protocmp.Transform()); diff != "" {
		t.Error(diff)
	}
	if runs.user == "" || workflows.describer != runs.user {
		t.Errorf("user of the calls: engine %q, workflow %q", runs.user, workflows.describer)
	}
}

func TestADeadLetterShowsItsInputs(t *testing.T) {
	letter := aDeadLetter("current")
	var err error
	if letter.Inputs, err = structpb.NewStruct(map[string]any{"text": "Bug"}); err != nil {
		t.Fatal(err)
	}
	runs := &fakeRuns{letters: []*enginev1.DeadLetter{letter}}
	res := runsCall(t, &fakeWorkflows{versions: map[string]int32{"current": 2}}, runs, "/v1/dead-letters/"+deadLetterID)
	var got httpapi.DeadLetter
	if err := json.Unmarshal(res.body, &got); err != nil || res.status != http.StatusOK {
		t.Fatalf("status %d, %v: %s", res.status, err, res.body)
	}
	if got.Id.String() != deadLetterID || got.Inputs == nil || (*got.Inputs)["text"] != "Bug" || *got.WorkflowVersion != 2 {
		t.Errorf("dead letter = %s", res.body)
	}
	if diff := cmp.Diff(proto.Message(&enginev1.GetDeadLetterRequest{DeadLetterId: deadLetterID}), runs.request, protocmp.Transform()); diff != "" {
		t.Error(diff)
	}
}
