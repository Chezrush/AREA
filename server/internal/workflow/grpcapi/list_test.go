package grpcapi_test

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/testing/protocmp"
	"google.golang.org/protobuf/types/known/timestamppb"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
)

const (
	all       = workflowv1.ListState_LIST_STATE_UNSPECIFIED
	on        = workflowv1.ListState_LIST_STATE_ON
	paused    = workflowv1.ListState_LIST_STATE_PAUSED
	attention = workflowv1.ListState_LIST_STATE_ATTENTION
)

func (f *fakeEngine) LatestRuns(_ context.Context, in *enginev1.LatestRunsRequest, _ ...grpc.CallOption) (*enginev1.LatestRunsResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.runRequests = append(f.runRequests, in)
	if f.runsDown {
		return nil, status.Error(codes.Unavailable, "down")
	}
	res := &enginev1.LatestRunsResponse{}
	for _, id := range in.GetWorkflowIds() {
		if run := f.runs[id]; run != nil {
			res.Runs = append(res.Runs, run)
		}
	}
	return res, nil
}

// ran makes the last run of w have this status, at this node.
func (e *env) ran(w *workflowv1.Workflow, state enginev1.RunStatus, node string) *enginev1.LatestRun {
	run := &enginev1.LatestRun{
		WorkflowId: w.GetId(), RunId: uuid.NewV7().String(), WorkflowVersionId: w.GetVersionId(), Status: state,
		CreatedAt: timestamppb.New(e.clock.Now()), NodeId: node,
	}
	if e.engine.runs == nil {
		e.engine.runs = map[string]*enginev1.LatestRun{}
	}
	e.engine.runs[w.GetId()] = run
	return run
}

// save creates a workflow after the others.
func (e *env) save(t *testing.T, user uuid.UUID, name string, enabled bool, g *workflowv1.Graph) *workflowv1.Workflow {
	t.Helper()
	e.clock.Advance(time.Second)
	res, err := e.server.Create(as(user), &workflowv1.CreateRequest{Name: name, Enabled: &enabled, Graph: g})
	if err != nil {
		t.Fatal(err)
	}
	return res.GetWorkflow()
}

// names pages through a list, and returns its names with the counts of its first page.
func (e *env) names(t *testing.T, user uuid.UUID, ask *workflowv1.ListRequest) ([]string, *workflowv1.ListCounts) {
	t.Helper()
	names := []string{}
	var counts *workflowv1.ListCounts
	for {
		res, err := e.server.List(as(user), ask)
		if err != nil {
			t.Fatal(err)
		}
		if (res.GetCounts() != nil) != (ask.GetCursor() == "") {
			t.Errorf("counts %v with the cursor %q", res.GetCounts(), ask.GetCursor())
		}
		if ask.GetCursor() == "" {
			counts = res.GetCounts()
		}
		for _, w := range res.GetWorkflows() {
			names = append(names, w.GetName())
		}
		if ask.Cursor = res.GetNextCursor(); ask.GetCursor() == "" {
			return names, counts
		}
	}
}

func TestListFilters(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	e.save(t, user, "Release notes", true, graph(t, "x"))
	failed := e.save(t, user, "École: RELEASE failed", false, graph(t, "x"))
	e.save(t, user, "Evening light", true, lampGraph(t))
	morning := e.save(t, user, "Morning light", false, lampGraph(t))
	if _, err := e.patch(user, &workflowv1.PatchRequest{WorkflowId: morning.GetId(), Description: new("La lampe du réveil")}); err != nil {
		t.Fatal(err)
	}
	e.save(t, user, "Plain", true, graph(t, "x"))
	e.save(t, uuid.NewV7(), "Release of someone else", true, lampGraph(t))
	e.ran(failed, enginev1.RunStatus_RUN_STATUS_FAILED, "2")
	e.accounts.statuses = map[string]connectorv1.CheckStatus{"lamp": needsReauth}

	for name, tc := range map[string]struct {
		filter *workflowv1.ListRequest
		// want is the list of each state, newest first.
		want map[workflowv1.ListState][]string
	}{
		"no filter": {&workflowv1.ListRequest{}, map[workflowv1.ListState][]string{
			all:    {"Plain", "Morning light", "Evening light", "École: RELEASE failed", "Release notes"},
			on:     {"Plain", "Evening light", "Release notes"},
			paused: {"Morning light", "École: RELEASE failed"}, attention: {"Morning light", "Evening light", "École: RELEASE failed"},
		}},
		"name": {&workflowv1.ListRequest{Query: "release"}, map[workflowv1.ListState][]string{
			all: {"École: RELEASE failed", "Release notes"}, on: {"Release notes"},
			paused: {"École: RELEASE failed"}, attention: {"École: RELEASE failed"},
		}},
		"name with an accent": {&workflowv1.ListRequest{Query: "éCOLE"}, map[workflowv1.ListState][]string{
			all: {"École: RELEASE failed"}, on: {}, paused: {"École: RELEASE failed"}, attention: {"École: RELEASE failed"},
		}},
		"name or service": {&workflowv1.ListRequest{Query: "pl", QueryProviderIds: []string{"lamp"}}, map[workflowv1.ListState][]string{
			all: {"Plain", "Morning light", "Evening light"}, on: {"Plain", "Evening light"},
			paused: {"Morning light"}, attention: {"Morning light", "Evening light"},
		}},
		"service": {&workflowv1.ListRequest{ProviderId: "lamp"}, map[workflowv1.ListState][]string{
			all: {"Morning light", "Evening light"}, on: {"Evening light"}, paused: {"Morning light"}, attention: {"Morning light", "Evening light"},
		}},
		"service and name": {&workflowv1.ListRequest{ProviderId: "lamp", Query: "even"}, map[workflowv1.ListState][]string{
			all: {"Evening light"}, on: {"Evening light"}, paused: {}, attention: {"Evening light"},
		}},
		"without the accent": {&workflowv1.ListRequest{Query: "ecole"}, map[workflowv1.ListState][]string{
			all: {"École: RELEASE failed"}, on: {}, paused: {"École: RELEASE failed"}, attention: {"École: RELEASE failed"},
		}},
		"description": {&workflowv1.ListRequest{Query: "REVEIL"}, map[workflowv1.ListState][]string{
			all: {"Morning light"}, on: {}, paused: {"Morning light"}, attention: {"Morning light"},
		}},
		"no match": {&workflowv1.ListRequest{Query: "%"}, map[workflowv1.ListState][]string{all: {}, on: {}, paused: {}, attention: {}}},
	} {
		t.Run(name, func(t *testing.T) {
			size := func(state workflowv1.ListState) int32 { return int32(len(tc.want[state])) } //nolint:gosec // G115: a few names
			counts := &workflowv1.ListCounts{All: size(all), On: size(on), Paused: size(paused), Attention: new(size(attention))}
			for state, want := range tc.want {
				for _, limit := range []int32{1, 2, 20} {
					got, gotCounts := e.names(t, user, &workflowv1.ListRequest{
						Limit: limit, State: state, Query: tc.filter.GetQuery(),
						QueryProviderIds: tc.filter.GetQueryProviderIds(), ProviderId: tc.filter.GetProviderId(),
					})
					if diff := cmp.Diff(want, got); diff != "" {
						t.Errorf("%v by %d (-want +got):\n%s", state, limit, diff)
					}
					if diff := cmp.Diff(counts, gotCounts, protocmp.Transform()); diff != "" {
						t.Errorf("counts with %v (-want +got):\n%s", state, diff)
					}
				}
			}
		})
	}
}

func TestACursorBelongsToItsFilters(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	for range 3 {
		e.save(t, user, "a", true, graph(t, "x"))
	}
	filters := []*workflowv1.ListRequest{{}, {Query: "a"}, {State: on}, {ProviderId: "demo"}, {Query: "a", State: on}}
	for i, from := range filters {
		from.Limit = 1
		res, err := e.server.List(as(user), from)
		if err != nil || res.GetNextCursor() == "" {
			t.Fatalf("%v: %v, %v", from, res, err)
		}
		for j, to := range filters {
			_, err := e.server.List(as(user), &workflowv1.ListRequest{
				Limit: 2, Cursor: res.GetNextCursor(), Query: to.GetQuery(), State: to.GetState(), ProviderId: to.GetProviderId(),
			})
			if i == j {
				if err != nil {
					t.Errorf("cursor of %v: %v", from, err)
				}
				continue
			}
			wantStatus(t, err, codes.InvalidArgument, "request.invalid")
		}
	}
}

// Workflows of one instant are ordered by their identifier, across pages too.
func TestWorkflowsOfTheSameInstantAreEachListedOnce(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	want := []string{"5", "4", "3", "2", "1"}
	for _, name := range slices.Backward(want) {
		e.create(t, user, name, "")
	}
	for _, limit := range []int32{1, 2, 5} {
		got, _ := e.names(t, user, &workflowv1.ListRequest{Limit: limit, State: on})
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("by %d (-want +got):\n%s", limit, diff)
		}
	}
}

func TestTextsThatCannotBeSearched(t *testing.T) {
	e := newEnv(t)
	for _, text := range []string{"a\x00", strings.Repeat("é", 101)} {
		_, err := e.server.List(as(uuid.NewV7()), &workflowv1.ListRequest{Query: text})
		wantStatus(t, err, codes.InvalidArgument, "request.invalid")
	}
}

// A corrected workflow stops asking for attention before its next run.
func TestAFailureCountsUntilTheWorkflowIsEdited(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	w := e.save(t, user, "a", false, graph(t, "x"))
	run := e.ran(w, enginev1.RunStatus_RUN_STATUS_FAILED, "2")
	reported := func() workflowv1.Attention {
		t.Helper()
		res, err := e.server.List(as(user), &workflowv1.ListRequest{})
		if err != nil {
			t.Fatal(err)
		}
		if diff := cmp.Diff(run, res.GetWorkflows()[0].GetSummary().GetLastRun(), protocmp.Transform()); diff != "" {
			t.Errorf("last run (-want +got):\n%s", diff)
		}
		waiting, _ := e.names(t, user, &workflowv1.ListRequest{State: attention})
		if int(res.GetCounts().GetAttention()) != len(waiting) {
			t.Errorf("counts %v, listed %v", res.GetCounts(), waiting)
		}
		return res.GetWorkflows()[0].GetSummary().GetAttention()
	}
	if got := reported(); got != workflowv1.Attention_ATTENTION_FAILED {
		t.Errorf("after the failure: %v", got)
	}
	if _, err := e.patch(user, &workflowv1.PatchRequest{WorkflowId: w.GetId(), Name: new("b")}); err != nil {
		t.Fatal(err)
	}
	if got := reported(); got != workflowv1.Attention_ATTENTION_FAILED {
		t.Errorf("after a rename: %v", got)
	}
	if _, err := e.server.Update(as(user), &workflowv1.UpdateRequest{WorkflowId: w.GetId(), Name: "b", Graph: graph(t, "y")}); err != nil {
		t.Fatal(err)
	}
	if got := reported(); got != workflowv1.Attention_ATTENTION_NONE {
		t.Errorf("after an edit: %v", got)
	}
}

func TestEachItemHasASummary(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	never := e.save(t, user, "never ran", true, graph(t, "x"))
	first := e.save(t, user, "first step", true, lampGraph(t))
	middle := e.save(t, user, "middle", true, lampGraph(t))
	edited := e.save(t, user, "edited", true, graph(t, "x"))
	failed := e.save(t, user, "failed", true, graph(t, "x"))
	queued := e.save(t, user, "queued", true, graph(t, "x"))
	runs := map[string]*enginev1.LatestRun{
		first.GetId():  e.ran(first, enginev1.RunStatus_RUN_STATUS_RUNNING, "trigger"),
		middle.GetId(): e.ran(middle, enginev1.RunStatus_RUN_STATUS_RETRYING, "3"),
		edited.GetId(): e.ran(edited, enginev1.RunStatus_RUN_STATUS_RUNNING, "2"),
		failed.GetId(): e.ran(failed, enginev1.RunStatus_RUN_STATUS_FAILED, "2"),
		queued.GetId(): e.ran(queued, enginev1.RunStatus_RUN_STATUS_QUEUED, ""),
	}
	if _, err := e.server.Update(as(user), &workflowv1.UpdateRequest{WorkflowId: edited.GetId(), Name: "edited", Graph: graph(t, "y")}); err != nil {
		t.Fatal(err)
	}
	const (
		none   = workflowv1.Attention_ATTENTION_NONE
		reauth = workflowv1.Attention_ATTENTION_NEEDS_REAUTH
	)
	want := map[string]*workflowv1.WorkflowSummary{
		never.GetId():  {ProviderIds: []string{"demo"}, Attention: none},
		first.GetId():  {ProviderIds: []string{"demo", "lamp"}, Attention: reauth, RunningStep: &workflowv1.RunningStep{Index: 1, Total: 5, NodeId: "trigger"}},
		middle.GetId(): {ProviderIds: []string{"demo", "lamp"}, Attention: reauth, RunningStep: &workflowv1.RunningStep{Index: 4, Total: 5, NodeId: "3"}},
		// The run goes on with a version that is not the one listed.
		edited.GetId(): {ProviderIds: []string{"demo"}, Attention: none},
		failed.GetId(): {ProviderIds: []string{"demo"}, Attention: workflowv1.Attention_ATTENTION_FAILED},
		queued.GetId(): {ProviderIds: []string{"demo"}, Attention: none},
	}
	for id, run := range runs {
		want[id].LastRun = run
	}
	check := func(want map[string]*workflowv1.WorkflowSummary) {
		t.Helper()
		res, err := e.server.List(as(user), &workflowv1.ListRequest{})
		if err != nil {
			t.Fatal(err)
		}
		got := map[string]*workflowv1.WorkflowSummary{}
		for _, w := range res.GetWorkflows() {
			got[w.GetId()] = w.GetSummary()
		}
		if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
			t.Errorf("summaries (-want +got):\n%s", diff)
		}
	}
	e.accounts.statuses = map[string]connectorv1.CheckStatus{"lamp": needsReauth}
	check(want)

	// A service that was never connected comes first, then a lost connection.
	e.accounts.statuses = map[string]connectorv1.CheckStatus{"lamp": missing, "demo": needsReauth}
	for _, summary := range want {
		summary.Attention = reauth
		if slices.Contains(summary.GetProviderIds(), "lamp") {
			summary.Attention = workflowv1.Attention_ATTENTION_SERVICE_MISSING
		}
	}
	check(want)
}

func TestTheListAnswersWithoutEngineOrConnector(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	w := e.save(t, user, "a", true, graph(t, "x"))
	run := e.ran(w, enginev1.RunStatus_RUN_STATUS_FAILED, "2")
	for name, tc := range map[string]struct {
		engineDown, connectorDown bool
		lastRun                   *enginev1.LatestRun
	}{
		"engine":    {true, false, nil},
		"connector": {false, true, run},
		"both":      {true, true, nil},
	} {
		t.Run(name, func(t *testing.T) {
			e.engine.runsDown, e.accounts.down = tc.engineDown, tc.connectorDown
			res, err := e.server.List(as(user), &workflowv1.ListRequest{State: on})
			if err != nil || len(res.GetWorkflows()) != 1 {
				t.Fatalf("list = %v, %v", res, err)
			}
			want := &workflowv1.WorkflowSummary{ProviderIds: []string{"demo"}, LastRun: tc.lastRun}
			if diff := cmp.Diff(want, res.GetWorkflows()[0].GetSummary(), protocmp.Transform()); diff != "" {
				t.Errorf("summary (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(&workflowv1.ListCounts{All: 1, On: 1}, res.GetCounts(), protocmp.Transform()); diff != "" {
				t.Errorf("counts (-want +got):\n%s", diff)
			}
			_, err = e.server.List(as(user), &workflowv1.ListRequest{State: attention})
			wantStatus(t, err, codes.Unavailable, "server.unavailable")
		})
	}
}

func TestAListOfFiftyAsksEachServiceOnce(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	for i := range 50 {
		e.save(t, user, fmt.Sprint("workflow ", i), true, lampGraph(t))
	}
	e.accounts.requests = nil
	res, err := e.server.List(as(user), &workflowv1.ListRequest{Limit: 50, Query: "workflow", State: on})
	if err != nil || len(res.GetWorkflows()) != 50 {
		t.Fatalf("%d workflows, %v", len(res.GetWorkflows()), err)
	}
	if len(e.engine.runRequests) != 1 || len(e.accounts.requests) != 1 {
		t.Fatalf("%d calls to engine and %d to connector, want one of each", len(e.engine.runRequests), len(e.accounts.requests))
	}
	if ask := e.engine.runRequests[0]; ask.GetUserId() != user.String() || len(ask.GetWorkflowIds()) != 50 {
		t.Errorf("engine was asked %v", ask)
	}
}
