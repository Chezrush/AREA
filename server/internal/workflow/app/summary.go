package app

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"uuid"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// latestRunsBatch is how many workflows engine accepts in one LatestRuns.
const latestRunsBatch = 1000

// signals is what engine and connector know of the workflows of a list.
type signals struct {
	runs    map[uuid.UUID]*enginev1.LatestRun
	blocked map[string]workflowv1.BlockerReason
	// err tells why one of them is missing: no attention can be given then.
	err error
}

// signals asks engine and connector at once about every workflow of list.
func (s *Service) signals(ctx context.Context, userID uuid.UUID, list []Overview) signals {
	known := signals{blocked: map[string]workflowv1.BlockerReason{}}
	var providers []string
	for _, o := range list {
		for _, id := range o.ProviderIDs {
			if !slices.Contains(providers, id) {
				providers = append(providers, id)
			}
		}
	}
	var (
		calls         sync.WaitGroup
		blockers      []*workflowv1.Blocker
		noConnections error
	)
	calls.Go(func() { blockers, noConnections = s.blockers(ctx, optionalTimeout, userID, providers) })
	calls.Go(func() { known.runs, known.err = s.latestRuns(ctx, userID, list) })
	calls.Wait()
	if noConnections != nil {
		known.err = noConnections
	}
	for _, b := range blockers {
		known.blocked[b.GetProviderId()] = b.GetReason()
	}
	return known
}

func (s *Service) latestRuns(ctx context.Context, userID uuid.UUID, list []Overview) (map[uuid.UUID]*enginev1.LatestRun, error) {
	ctx, cancel := context.WithTimeout(ctx, optionalTimeout)
	defer cancel()
	runs := make(map[uuid.UUID]*enginev1.LatestRun, len(list))
	for batch := range slices.Chunk(list, latestRunsBatch) {
		ids := make([]string, len(batch))
		for i, o := range batch {
			ids[i] = o.ID.String()
		}
		res, err := s.engine.LatestRuns(ctx, &enginev1.LatestRunsRequest{UserId: userID.String(), WorkflowIds: ids})
		if err != nil {
			return nil, apperr.Wrap(apperr.ServerUnavailable, err, "The last runs cannot be read.")
		}
		for _, run := range res.GetRuns() {
			id, err := uuid.Parse(run.GetWorkflowId())
			if err != nil {
				return nil, fmt.Errorf("engine sent the workflow id %q: %w", run.GetWorkflowId(), err)
			}
			runs[id] = run
		}
	}
	return runs, nil
}

// attention is unset when a signal is missing. A failure counts until the
// workflow is edited: the run of another version says nothing of this one.
func (k signals) attention(o Overview) workflowv1.Attention {
	uses := func(reason workflowv1.BlockerReason) bool {
		return slices.ContainsFunc(o.ProviderIDs, func(id string) bool { return k.blocked[id] == reason })
	}
	switch {
	case k.err != nil:
		return workflowv1.Attention_ATTENTION_UNSPECIFIED
	case uses(workflowv1.BlockerReason_BLOCKER_REASON_MISSING):
		return workflowv1.Attention_ATTENTION_SERVICE_MISSING
	case uses(workflowv1.BlockerReason_BLOCKER_REASON_NEEDS_REAUTH):
		return workflowv1.Attention_ATTENTION_NEEDS_REAUTH
	case k.runs[o.ID].GetStatus() == enginev1.RunStatus_RUN_STATUS_FAILED && k.runs[o.ID].GetWorkflowVersionId() == o.VersionID.String():
		return workflowv1.Attention_ATTENTION_FAILED
	}
	return workflowv1.Attention_ATTENTION_NONE
}

func (k signals) inState(o Overview, state workflowv1.ListState) bool {
	switch state {
	case workflowv1.ListState_LIST_STATE_ON:
		return o.Enabled
	case workflowv1.ListState_LIST_STATE_PAUSED:
		return !o.Enabled
	case workflowv1.ListState_LIST_STATE_ATTENTION:
		return k.attention(o) != workflowv1.Attention_ATTENTION_NONE
	default:
		return true
	}
}

// count applies each state to list.
func (k signals) count(list []Overview) *workflowv1.ListCounts {
	in := func(state workflowv1.ListState) int32 {
		var n int32
		for _, o := range list {
			if k.inState(o, state) {
				n++
			}
		}
		return n
	}
	counts := &workflowv1.ListCounts{
		All: in(workflowv1.ListState_LIST_STATE_UNSPECIFIED), On: in(workflowv1.ListState_LIST_STATE_ON),
		Paused: in(workflowv1.ListState_LIST_STATE_PAUSED),
	}
	if k.err == nil {
		counts.Attention = new(in(workflowv1.ListState_LIST_STATE_ATTENTION))
	}
	return counts
}

func (k signals) summary(w Workflow) *workflowv1.WorkflowSummary {
	providers, run := providersOf(w.Graph), k.runs[w.ID]
	return &workflowv1.WorkflowSummary{
		ProviderIds: providers, LastRun: run, RunningStep: runningStep(run, w),
		Attention: k.attention(Overview{ID: w.ID, VersionID: w.VersionID, ProviderIDs: providers}),
	}
}

// runningStep places the last node that run started in the graph of w. It is nil
// when the run does not run, or runs another version.
func runningStep(run *enginev1.LatestRun, w Workflow) *workflowv1.RunningStep {
	switch run.GetStatus() {
	case enginev1.RunStatus_RUN_STATUS_RUNNING, enginev1.RunStatus_RUN_STATUS_RETRYING:
	default:
		return nil
	}
	if run.GetNodeId() == "" || run.GetWorkflowVersionId() != w.VersionID.String() {
		return nil
	}
	// A saved graph is a tree: each node has at most one parent.
	parent, children := map[string]string{}, map[string][]string{}
	for _, e := range w.Graph.GetEdges() {
		parent[e.GetTo()] = e.GetFrom()
		children[e.GetFrom()] = append(children[e.GetFrom()], e.GetTo())
	}
	step := &workflowv1.RunningStep{Index: 1, NodeId: run.GetNodeId()}
	for node := parent[run.GetNodeId()]; node != ""; node = parent[node] {
		step.Index++
	}
	step.Total = step.GetIndex() - 1
	for level := []string{run.GetNodeId()}; len(level) > 0; step.Total++ {
		var next []string
		for _, node := range level {
			next = append(next, children[node]...)
		}
		level = next
	}
	return step
}
