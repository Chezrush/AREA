package httpapi_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"
	"google.golang.org/protobuf/types/known/structpb"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/gateway/httpapi"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

func startRun(t *testing.T, workflows *fakeWorkflows, runs *fakeRuns, limits httpapi.AuthLimits, body string) response {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, runsPath, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer live")
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	identity := &fakeIdentity{live: map[string]bool{"live": true}}
	server := httpapi.NewServer(fakeChecker{}, identity, time.Second, fakeConnector{}, time.Second, workflows, time.Second, runs, time.Second, oauthSettings, limits)
	return serveRequest(t, loadContract(t), server, req)
}

func TestStartRunQueuesTheVersionThatWorkflowNames(t *testing.T) {
	given, err := structpb.NewStruct(map[string]any{"title": "Bug"})
	if err != nil {
		t.Fatal(err)
	}
	for body, values := range map[string]*structpb.Struct{`{"triggerValues":{"title":"Bug"}}`: given, "{}": {}, "": {}} {
		workflows, runs := &fakeWorkflows{}, &fakeRuns{}
		res := startRun(t, workflows, runs, noLimits(), body)
		var started httpapi.RunStarted
		if err := json.Unmarshal(res.body, &started); err != nil || res.status != http.StatusAccepted {
			t.Fatalf("body %q: status %d, %v: %s", body, res.status, err, res.body)
		}
		if started.RunId.String() != runID || res.header.Get("Location") != "../../runs/"+runID {
			t.Errorf("run %s at %q", started.RunId, res.header.Get("Location"))
		}
		prepared := &workflowv1.PrepareRunRequest{WorkflowId: workflowID, TriggerValues: values}
		if diff := cmp.Diff(prepared, workflows.request, protocmp.Transform()); diff != "" {
			t.Errorf("workflow was asked (-want +got):\n%s", diff)
		}
		queued := &enginev1.StartRunRequest{WorkflowId: workflowID, WorkflowVersionId: oldVersion, TriggerOutputs: values}
		if diff := cmp.Diff(queued, runs.request, protocmp.Transform()); diff != "" {
			t.Errorf("engine was asked (-want +got):\n%s", diff)
		}
		if runs.user == "" || workflows.user != runs.user {
			t.Errorf("user of the calls: workflow %q, engine %q", workflows.user, runs.user)
		}
	}
}

func TestAWorkflowThatCannotRunReachesNoEngine(t *testing.T) {
	refusal := apperr.ToGRPC("area.workflow", apperr.Invalid(apperr.Field{Pointer: "/triggerValues/nope", Code: apperr.ValidationInvalid}))
	runs := &fakeRuns{}
	res := startRun(t, &fakeWorkflows{err: refusal}, runs, noLimits(), `{"triggerValues":{"nope":1}}`)
	if res.status != http.StatusUnprocessableEntity || !strings.Contains(string(res.body), "/triggerValues/nope") {
		t.Errorf("status %d: %s", res.status, res.body)
	}
	if runs.request != nil {
		t.Errorf("engine was asked %v", runs.request)
	}
}

func TestStartedRunsAreLimitedPerUser(t *testing.T) {
	limits := noLimits()
	limits.Runs = httpapi.UserLimit{PerUser: 2, Window: time.Minute}
	for i, want := range []int{http.StatusAccepted, http.StatusAccepted, http.StatusTooManyRequests} {
		runs := &fakeRuns{}
		res := startRun(t, &fakeWorkflows{}, runs, limits, "{}")
		if res.status != want || (runs.request == nil) != (want == http.StatusTooManyRequests) {
			t.Errorf("run %d: status %d, engine was asked %v", i+1, res.status, runs.request)
		}
	}
	// Without the counters, runs still start.
	limits.Limiter = &fakeLimiter{err: errors.New("redis is down")}
	if res := startRun(t, &fakeWorkflows{}, &fakeRuns{}, limits, "{}"); res.status != http.StatusAccepted {
		t.Errorf("without counters: status %d", res.status)
	}
}
