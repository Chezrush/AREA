package httpapi_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	"github.com/Chezrush/AREA/server/internal/gateway/httpapi"
)

// aFailedRun received a title, retried its reaction "2" twice and never reached "d".
func aFailedRun(t *testing.T) *enginev1.Run {
	t.Helper()
	received, err := structpb.NewStruct(map[string]any{"title": "Bug"})
	if err != nil {
		t.Fatal(err)
	}
	run := aRun("current")
	at := run.GetCreatedAt().AsTime()
	run.Status, run.FailedNodeId, run.ErrorCode = enginev1.RunStatus_RUN_STATUS_FAILED, "2", "provider.rate_limited"
	run.TriggerOutputs = received
	run.Steps = []*enginev1.Step{
		{NodeId: "trigger", Status: enginev1.StepStatus_STEP_STATUS_SUCCEEDED, Attempt: 1},
		{
			NodeId: "2", Status: enginev1.StepStatus_STEP_STATUS_FAILED, Attempt: 2, ErrorCode: "provider.rate_limited",
			Attempts: []*enginev1.StepAttempt{
				{Attempt: 1, StartedAt: timestamppb.New(at), ErrorCode: "provider.unavailable"},
				{Attempt: 2, StartedAt: timestamppb.New(at.Add(time.Minute)), ErrorCode: "provider.rate_limited"},
			},
			Failure: &enginev1.StepFailure{ProviderStatus: 429, RetryAfter: durationpb.New(1500 * time.Millisecond)},
		},
		{NodeId: "c", Status: enginev1.StepStatus_STEP_STATUS_SKIPPED, SkippedReason: enginev1.SkippedReason_SKIPPED_REASON_PREVIOUS_FAILED},
		{NodeId: "d", Status: enginev1.StepStatus_STEP_STATUS_SKIPPED, SkippedReason: enginev1.SkippedReason_SKIPPED_REASON_BRANCH_NOT_TAKEN},
	}
	return run
}

func TestGetRunExplainsAFailure(t *testing.T) {
	run := aFailedRun(t)
	res := runsCall(t, &fakeWorkflows{versions: map[string]int32{"current": 2}}, &fakeRuns{runs: []*enginev1.Run{run}}, "/v1/runs/"+runID)
	var body httpapi.Run
	if err := json.Unmarshal(res.body, &body); err != nil || res.status != http.StatusOK {
		t.Fatalf("status %d, %v: %s", res.status, err, res.body)
	}

	if diff := cmp.Diff(map[string]any{"title": "Bug"}, *body.TriggerOutputs); diff != "" {
		t.Errorf("trigger outputs (-want +got):\n%s", diff)
	}
	skipped := []httpapi.SkippedStep{
		{NodeId: "c", Reason: httpapi.SkippedStepReasonPreviousFailed}, {NodeId: "d", Reason: httpapi.SkippedStepReasonBranchNotTaken},
	}
	if diff := cmp.Diff(skipped, *body.SkippedSteps); diff != "" {
		t.Errorf("skipped steps (-want +got):\n%s", diff)
	}
	steps := *body.Steps
	if len(steps) != 2 || steps[0].AttemptLog != nil || steps[0].ErrorDetail != nil {
		t.Fatalf("steps = %s", res.body)
	}
	at, unavailable, limited := run.GetCreatedAt().AsTime(), "provider.unavailable", "provider.rate_limited"
	log := []httpapi.StepAttempt{{Attempt: 1, At: at, ErrorCode: &unavailable}, {Attempt: 2, At: at.Add(time.Minute), ErrorCode: &limited}}
	if diff := cmp.Diff(log, *steps[1].AttemptLog); diff != "" {
		t.Errorf("attempts (-want +got):\n%s", diff)
	}
	status, wait := 429, 2
	if diff := cmp.Diff(&httpapi.StepErrorDetail{ProviderStatus: &status, RetryAfterSeconds: &wait}, steps[1].ErrorDetail); diff != "" {
		t.Errorf("error detail (-want +got):\n%s", diff)
	}
}

// engine could not read the graph at the last attempt, so it recorded no step
// after the failed one.
func TestAFailedRunNamesTheNodesThatEngineCouldNotRecord(t *testing.T) {
	failed, branch := httpapi.SkippedStepReasonPreviousFailed, httpapi.SkippedStepReasonBranchNotTaken
	step := func(id string, status enginev1.StepStatus, outputs map[string]any) *enginev1.Step {
		published, err := structpb.NewStruct(outputs)
		if err != nil {
			t.Fatal(err)
		}
		return &enginev1.Step{NodeId: id, Status: status, Attempt: 1, Outputs: published}
	}
	const succeeded, broken = enginev1.StepStatus_STEP_STATUS_SUCCEEDED, enginev1.StepStatus_STEP_STATUS_FAILED
	for name, tt := range map[string]struct {
		status enginev1.RunStatus
		steps  []*enginev1.Step
		want   []httpapi.SkippedStep
	}{
		"at the trigger": {enginev1.RunStatus_RUN_STATUS_FAILED, []*enginev1.Step{step("trigger", broken, nil)}, []httpapi.SkippedStep{
			{NodeId: "c", Reason: failed}, {NodeId: "d", Reason: failed}, {NodeId: "2", Reason: failed},
		}},
		"at the condition": {enginev1.RunStatus_RUN_STATUS_FAILED, []*enginev1.Step{step("trigger", succeeded, nil), step("c", broken, nil)}, []httpapi.SkippedStep{
			{NodeId: "d", Reason: failed}, {NodeId: "2", Reason: failed},
		}},
		// The branch that holds was ruled out, not failed.
		"after the condition": {
			enginev1.RunStatus_RUN_STATUS_FAILED,
			[]*enginev1.Step{step("trigger", succeeded, nil), step("c", succeeded, map[string]any{"result": false}), step("2", broken, nil)},
			[]httpapi.SkippedStep{{NodeId: "d", Reason: branch}},
		},
		"rejected in review": {
			enginev1.RunStatus_RUN_STATUS_REJECTED,
			[]*enginev1.Step{step("trigger", succeeded, nil), step("c", succeeded, map[string]any{"result": true})},
			[]httpapi.SkippedStep{{NodeId: "d", Reason: httpapi.SkippedStepReasonNotApproved}, {NodeId: "2", Reason: branch}},
		},
		"expired in review": {enginev1.RunStatus_RUN_STATUS_EXPIRED, []*enginev1.Step{step("trigger", succeeded, nil), step("c", succeeded, nil)}, []httpapi.SkippedStep{
			{NodeId: "d", Reason: httpapi.SkippedStepReasonNotApproved}, {NodeId: "2", Reason: httpapi.SkippedStepReasonNotApproved},
		}},
		"not finished": {enginev1.RunStatus_RUN_STATUS_RETRYING, []*enginev1.Step{step("trigger", enginev1.StepStatus_STEP_STATUS_RETRYING, nil)}, []httpapi.SkippedStep{}},
	} {
		t.Run(name, func(t *testing.T) {
			run := aRun("current")
			run.Status, run.Steps = tt.status, tt.steps
			res := runsCall(t, &fakeWorkflows{versions: map[string]int32{"current": 2}}, &fakeRuns{runs: []*enginev1.Run{run}}, "/v1/runs/"+runID)
			var body httpapi.Run
			if err := json.Unmarshal(res.body, &body); err != nil || res.status != http.StatusOK {
				t.Fatalf("status %d, %v: %s", res.status, err, res.body)
			}
			if diff := cmp.Diff(tt.want, *body.SkippedSteps); diff != "" {
				t.Errorf("skipped steps (-want +got):\n%s", diff)
			}
		})
	}
}

func TestGetRunNamesItsReplay(t *testing.T) {
	run := aFailedRun(t)
	run.ReplayRunId = replayID
	res := runsCall(t, &fakeWorkflows{versions: map[string]int32{"current": 2}}, &fakeRuns{runs: []*enginev1.Run{run}}, "/v1/runs/"+runID)
	var body httpapi.Run
	if err := json.Unmarshal(res.body, &body); err != nil || body.ReplayRunId == nil || body.ReplayRunId.String() != replayID {
		t.Errorf("status %d, %v: %s", res.status, err, res.body)
	}
}

func TestListsLeaveTheDetailOut(t *testing.T) {
	for _, path := range []string{runsPath, "/v1/runs"} {
		run := aFailedRun(t)
		res := runsCall(t, &fakeWorkflows{versions: map[string]int32{"current": 2}}, &fakeRuns{runs: []*enginev1.Run{run}}, path)
		if res.status != http.StatusOK {
			t.Fatalf("%s: status %d", path, res.status)
		}
		for _, key := range []string{"triggerOutputs", "skippedSteps", `"steps"`} {
			if strings.Contains(string(res.body), key) {
				t.Errorf("%s holds %s: %s", path, key, res.body)
			}
		}
	}
}

func TestAnUnchangedRunIsNotSentAgain(t *testing.T) {
	run := aFailedRun(t)
	get := func(known string) response {
		req := signedInRequest(t, "/v1/runs/"+runID)
		if known != "" {
			req.Header.Set("If-None-Match", known)
		}
		server := httpapi.NewServer(fakeChecker{}, &fakeIdentity{live: map[string]bool{"live": true}}, time.Second, fakeConnector{}, time.Second,
			&fakeWorkflows{versions: map[string]int32{"current": 2}}, time.Second, &fakeRuns{runs: []*enginev1.Run{run}}, time.Second, oauthSettings, noLimits())
		return serveRequest(t, loadContract(t), server, req)
	}
	first := get("")
	etag := first.header.Get("ETag")
	if first.status != http.StatusOK || etag == "" {
		t.Fatalf("status %d, ETag %q", first.status, etag)
	}
	if again := get(etag); again.status != http.StatusNotModified || len(again.body) != 0 || again.header.Get("ETag") != etag {
		t.Errorf("unchanged run: status %d, %d bytes, ETag %q", again.status, len(again.body), again.header.Get("ETag"))
	}
	run.Status = enginev1.RunStatus_RUN_STATUS_RETRYING
	if changed := get(etag); changed.status != http.StatusOK || changed.header.Get("ETag") == etag {
		t.Errorf("changed run: status %d, ETag %q", changed.status, changed.header.Get("ETag"))
	}
}
