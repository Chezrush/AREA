package httpapi

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"
	"uuid"

	openapitypes "github.com/oapi-codegen/runtime/types"
	"google.golang.org/protobuf/types/known/timestamppb"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

var runGroups = map[ListAllRunsParamsGroup]enginev1.RunGroup{
	ListAllRunsParamsGroupAttention: enginev1.RunGroup_RUN_GROUP_ATTENTION,
	ListAllRunsParamsGroupReview:    enginev1.RunGroup_RUN_GROUP_REVIEW,
}

// describeTimeout is what a page of the history waits for its names and nodes: it
// is shown without them rather than late.
const describeTimeout = time.Second

// ListAllRuns implements GET /v1/runs. engine filters the runs; workflow finds
// the workflows by name and describes the versions that ran. Only the search by
// name needs workflow: without it, the runs are listed undescribed.
func (s *Server) ListAllRuns(ctx context.Context, request ListAllRunsRequestObject) (ListAllRunsResponseObject, error) {
	ctx, cancel := context.WithTimeout(ctx, s.runsTimeout)
	defer cancel()
	params := request.Params
	ask := &enginev1.ListRunsRequest{WorkflowId: idParam(params.WorkflowId), From: timeParam(params.From), To: timeParam(params.To)}
	if params.Limit != nil {
		ask.Limit = int32(*params.Limit) //nolint:gosec // G115: the contract bounds it to 100
	}
	if params.Cursor != nil {
		if !utf8.ValidString(*params.Cursor) {
			return nil, apperr.New(apperr.RequestInvalid, "The cursor is unreadable.")
		}
		ask.Cursor = *params.Cursor
	}
	if params.Group != nil {
		ask.Group = runGroups[*params.Group]
	}
	if params.Status != nil {
		for _, wanted := range *params.Status {
			status, ok := keyOf(runStatuses, wanted)
			if !ok {
				return nil, apperr.New(apperr.RequestInvalid, "The parameter status is invalid.")
			}
			ask.Statuses = append(ask.Statuses, status)
		}
	}

	page := RunSummaryPage{Items: []RunSummary{}}
	matched, err := s.search(ctx, params.Q, &ask.WorkflowIds)
	if err != nil {
		return nil, err
	}
	if matched {
		res, err := s.runs.ListRuns(ctx, ask)
		if err != nil {
			return nil, err
		}
		described := s.describeSoon(ctx, res.GetRuns())
		for _, run := range res.GetRuns() {
			item, err := summaryBody(run, described[run.GetWorkflowVersionId()])
			if err != nil {
				return nil, err
			}
			page.Items = append(page.Items, item)
		}
		if next := res.GetNextCursor(); next != "" {
			page.NextCursor = &next
		}
	}
	id := requestid.FromContext(ctx)
	return ListAllRuns200JSONResponse{Body: page, Headers: ListAllRuns200ResponseHeaders{XRequestID: &id}}, nil
}

// describeSoon reads the versions of runs, or none when workflow does not answer
// within describeTimeout.
func (s *Server) describeSoon(ctx context.Context, runs []*enginev1.Run) map[string]*workflowv1.VersionDescription {
	ctx, cancel := context.WithTimeout(ctx, describeTimeout)
	defer cancel()
	described, err := describe(ctx, s, runs)
	if err != nil {
		s.auth.Logger.WarnContext(ctx, "runs listed without their workflows", slog.Any("error", err))
	}
	return described
}

// CountRuns implements GET /v1/runs/counts.
func (s *Server) CountRuns(ctx context.Context, request CountRunsRequestObject) (CountRunsResponseObject, error) {
	ctx, cancel := context.WithTimeout(ctx, s.runsTimeout)
	defer cancel()
	params := request.Params
	ask := &enginev1.CountRunsRequest{WorkflowId: idParam(params.WorkflowId), From: timeParam(params.From), To: timeParam(params.To)}
	matched, err := s.search(ctx, params.Q, &ask.WorkflowIds)
	if err != nil {
		return nil, err
	}
	counts := &enginev1.CountRunsResponse{}
	if matched {
		if counts, err = s.runs.CountRuns(ctx, ask); err != nil {
			return nil, err
		}
	}
	id := requestid.FromContext(ctx)
	return CountRuns200JSONResponse{
		Body: RunCounts{
			Total: int(counts.GetTotal()), Queued: int(counts.GetQueued()), Running: int(counts.GetRunning()),
			Retrying: int(counts.GetRetrying()), Suspended: int(counts.GetSuspended()), Succeeded: int(counts.GetSucceeded()),
			Failed: int(counts.GetFailed()), Rejected: int(counts.GetRejected()), Expired: int(counts.GetExpired()),
			Attention: int(counts.GetAttention()), Review: int(counts.GetReview()),
		},
		Headers: CountRuns200ResponseHeaders{XRequestID: &id},
	}, nil
}

// search puts in ids the workflows whose name contains q. It reports false when
// there is none, and so no run to ask engine for. Without q it asks nothing.
func (s *Server) search(ctx context.Context, q *RunSearch, ids *[]string) (bool, error) {
	if q == nil {
		return true, nil
	}
	if !utf8.ValidString(*q) {
		return false, apperr.New(apperr.RequestInvalid, "The parameter q is unreadable.")
	}
	text := strings.TrimSpace(*q)
	if text == "" {
		return true, nil
	}
	res, err := s.workflows.FindByName(ctx, &workflowv1.FindByNameRequest{Text: text})
	if err != nil {
		return false, err
	}
	*ids = res.GetWorkflowIds()
	return len(*ids) > 0, nil
}

// summaryBody is a run of a list. version is nil when its workflow was deleted or
// could not be read.
func summaryBody(run *enginev1.Run, version *workflowv1.VersionDescription) (RunSummary, error) {
	id, err := uuid.Parse(run.GetId())
	if err != nil {
		return RunSummary{}, fmt.Errorf("engine sent the run id %q: %w", run.GetId(), err)
	}
	workflowID, err := uuid.Parse(run.GetWorkflowId())
	if err != nil {
		return RunSummary{}, fmt.Errorf("run %s of the workflow id %q: %w", run.GetId(), run.GetWorkflowId(), err)
	}
	status, ok := runStatuses[run.GetStatus()]
	if !ok {
		return RunSummary{}, fmt.Errorf("run %s with the unknown status %v", run.GetId(), run.GetStatus())
	}
	body := RunSummary{
		Id: [16]byte(id), WorkflowId: [16]byte(workflowID), Status: status, CreatedAt: run.GetCreatedAt().AsTime(),
		StartedAt: optionalTime(run.GetStartedAt()), FinishedAt: optionalTime(run.GetFinishedAt()), NextRetryAt: optionalTime(run.GetNextRetryAt()),
		FailedNodeId: optionalString(run.GetFailedNodeId()), LastNodeId: optionalString(run.GetLastNodeId()), ErrorCode: optionalString(run.GetErrorCode()),
	}
	if body.FinishedAt != nil {
		// The clocks of two processes may differ by a little.
		duration := max(body.FinishedAt.Sub(body.CreatedAt).Milliseconds(), 0)
		body.DurationMs = &duration
	}
	if body.ReplayOf, err = optionalUUID(run.GetReplayOf()); err != nil {
		return RunSummary{}, fmt.Errorf("run %s replays %q: %w", run.GetId(), run.GetReplayOf(), err)
	}
	if version == nil {
		return body, nil
	}
	number, nodes := int(version.GetVersion()), make(RunNodes, len(version.GetNodes()))
	name, nothingToDo := version.GetWorkflowName(), false
	for i, n := range version.GetNodes() {
		if nodes[i], err = nodeBody(n); err != nil {
			return RunSummary{}, fmt.Errorf("run %s: %w", run.GetId(), err)
		}
		if n.GetId() == run.GetLastNodeId() && n.GetKind() == workflowv1.NodeKind_NODE_KIND_CONDITION {
			nothingToDo = status == RunStatusSucceeded
		}
	}
	body.WorkflowName, body.WorkflowVersion, body.Nodes, body.NothingToDo = &name, &number, &nodes, &nothingToDo
	return body, nil
}

func nodeBody(n *workflowv1.NodeDescription) (RunNode, error) {
	kind, ok := keyOf(nodeKinds, n.GetKind())
	if !ok {
		return RunNode{}, fmt.Errorf("node %q of unknown kind %v", n.GetId(), n.GetKind())
	}
	body := RunNode{
		NodeId: n.GetId(), Kind: RunNodeKind(kind),
		ServiceId: optionalString(n.GetProviderId()), ComponentId: optionalString(n.GetComponentId()),
	}
	if branch := n.GetBranch(); branch != workflowv1.Branch_BRANCH_UNSPECIFIED {
		taken := RunNodeBranchFalse
		if branch == workflowv1.Branch_BRANCH_TRUE {
			taken = RunNodeBranchTrue
		}
		body.Branch = &taken
	}
	return body, nil
}

// optionalString is nil for a field that the services leave empty.
func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

// optionalUUID is nil for an identifier that the services leave empty.
func optionalUUID(value string) (*openapitypes.UUID, error) {
	if value == "" {
		return nil, nil //nolint:nilnil // no identifier is not an error
	}
	id, err := uuid.Parse(value)
	if err != nil {
		return nil, fmt.Errorf("parse the identifier: %w", err)
	}
	return (*openapitypes.UUID)(&id), nil
}

func idParam(id *RunWorkflow) string {
	if id == nil {
		return ""
	}
	return uuid.UUID(*id).String()
}

func timeParam(t *time.Time) *timestamppb.Timestamp {
	if t == nil {
		return nil
	}
	return timestamppb.New(*t)
}
