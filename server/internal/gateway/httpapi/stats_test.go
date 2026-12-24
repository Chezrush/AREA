package httpapi_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/grpc/codes"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	"github.com/Chezrush/AREA/server/internal/gateway/httpapi"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

func TestGetRunStatsNamesTheWorkflowsThatFail(t *testing.T) {
	runs := &fakeRuns{stats: statsWithEveryField()}
	workflows := &fakeWorkflows{}

	res := runsCall(t, workflows, runs, "/v1/stats?from=2026-12-01&to=2026-12-23")

	if res.status != http.StatusOK {
		t.Fatalf("status %d: %s", res.status, res.body)
	}
	var body httpapi.RunStats
	if err := json.Unmarshal(res.body, &body); err != nil {
		t.Fatal(err)
	}
	want := &enginev1.GetRunStatsRequest{From: "2026-12-01", To: "2026-12-23"}
	if diff := cmp.Diff(proto.Message(want), runs.request, protocmp.Transform()); diff != "" {
		t.Error(diff)
	}
	if body.LongestSeconds == nil || *body.LongestSeconds != 1.5 {
		t.Errorf("longest duration = %s", res.body)
	}
	if runs.user == "" {
		t.Error("engine was asked without the user")
	}
	if len(body.FailingWorkflows) != 1 || body.FailingWorkflows[0].Name == nil || *body.FailingWorkflows[0].Name != workflows.workflow().GetName() {
		t.Errorf("failing workflows = %s", res.body)
	}
}

func TestGetRunStatsKeepsADeletedWorkflowWithoutAName(t *testing.T) {
	deleted := &fakeWorkflows{err: apperr.ToGRPC("area.workflow", apperr.New(apperr.WorkflowNotFound, "No such workflow."))}

	res := runsCall(t, deleted, &fakeRuns{stats: statsWithEveryField()}, "/v1/stats")

	var body httpapi.RunStats
	if err := json.Unmarshal(res.body, &body); err != nil {
		t.Fatal(err)
	}
	if res.status != http.StatusOK || len(body.FailingWorkflows) != 1 || body.FailingWorkflows[0].Name != nil {
		t.Errorf("status %d: %s", res.status, res.body)
	}
}

func TestGetRunStatsFailsWhenTheNamesCannotBeRead(t *testing.T) {
	down := &fakeWorkflows{err: status.Error(codes.Unavailable, "down")}

	res := runsCall(t, down, &fakeRuns{stats: statsWithEveryField()}, "/v1/stats")

	if res.status != http.StatusServiceUnavailable {
		t.Errorf("status %d: %s", res.status, res.body)
	}
}
