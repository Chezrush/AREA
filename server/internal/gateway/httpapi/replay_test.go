package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	"github.com/Chezrush/AREA/server/internal/gateway/httpapi"
)

func replayCall(t *testing.T, workflows *fakeWorkflows, runs *fakeRuns, path string) response {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, http.NoBody)
	req.Header.Set("Authorization", "Bearer live")
	req.Header.Set("Idempotency-Key", "click")
	identity := &fakeIdentity{live: map[string]bool{"live": true}}
	server := httpapi.NewServer(fakeChecker{}, identity, time.Second, fakeConnector{}, time.Second, workflows, time.Second, runs, time.Second, oauthSettings, noLimits())
	return serveRequest(t, loadContract(t), server, req)
}

func TestBothRoutesReplayTheSameRun(t *testing.T) {
	for path, location := range map[string]string{
		"/v1/runs/" + runID + "/replay":                "../" + replayID,
		"/v1/dead-letters/" + deadLetterID + "/replay": "../../runs/" + replayID,
	} {
		runs := &fakeRuns{runs: []*enginev1.Run{aRun("current")}, letters: []*enginev1.DeadLetter{aDeadLetter("current")}}
		res := replayCall(t, &fakeWorkflows{versions: map[string]int32{"current": 1}}, runs, path)
		var started httpapi.RunStarted
		if err := json.Unmarshal(res.body, &started); err != nil || res.status != http.StatusAccepted {
			t.Fatalf("%s: status %d, %v: %s", path, res.status, err, res.body)
		}
		if started.RunId.String() != replayID || res.header.Get("Location") != location {
			t.Errorf("%s: run %s at %q", path, started.RunId, res.header.Get("Location"))
		}
		want := &enginev1.ReplayRunRequest{RunId: runID, IdempotencyKey: "click"}
		if diff := cmp.Diff(want, runs.request, protocmp.Transform()); diff != "" {
			t.Errorf("%s: engine was asked (-want +got):\n%s", path, diff)
		}
	}
}

func TestARunOfADeletedWorkflowIsNotReplayed(t *testing.T) {
	runs := &fakeRuns{runs: []*enginev1.Run{aRun(deletedVersion)}}
	res := replayCall(t, &fakeWorkflows{}, runs, "/v1/runs/"+runID+"/replay")
	assertProblem(t, res, http.StatusConflict, "run.not_replayable")
	if _, asked := runs.request.(*enginev1.ReplayRunRequest); asked {
		t.Error("engine was asked to replay it")
	}
}
