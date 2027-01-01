package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"time"
	"unicode/utf8"
	"uuid"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/crypto"
	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

// Runs is what the gateway asks engine about past runs.
type Runs interface {
	ListRuns(ctx context.Context, in *enginev1.ListRunsRequest, opts ...grpc.CallOption) (*enginev1.ListRunsResponse, error)
	StartRun(ctx context.Context, in *enginev1.StartRunRequest, opts ...grpc.CallOption) (*enginev1.StartRunResponse, error)
	FindStartedRun(ctx context.Context, in *enginev1.FindStartedRunRequest, opts ...grpc.CallOption) (*enginev1.FindStartedRunResponse, error)
	CountRuns(ctx context.Context, in *enginev1.CountRunsRequest, opts ...grpc.CallOption) (*enginev1.CountRunsResponse, error)
	GetRun(ctx context.Context, in *enginev1.GetRunRequest, opts ...grpc.CallOption) (*enginev1.GetRunResponse, error)
	ReplayRun(ctx context.Context, in *enginev1.ReplayRunRequest, opts ...grpc.CallOption) (*enginev1.ReplayRunResponse, error)
	ListDeadLetters(ctx context.Context, in *enginev1.ListDeadLettersRequest, opts ...grpc.CallOption) (*enginev1.ListDeadLettersResponse, error)
	GetDeadLetter(ctx context.Context, in *enginev1.GetDeadLetterRequest, opts ...grpc.CallOption) (*enginev1.GetDeadLetterResponse, error)
	ListReviews(ctx context.Context, in *enginev1.ListReviewsRequest, opts ...grpc.CallOption) (*enginev1.ListReviewsResponse, error)
	GetReview(ctx context.Context, in *enginev1.GetReviewRequest, opts ...grpc.CallOption) (*enginev1.GetReviewResponse, error)
	DecideReview(ctx context.Context, in *enginev1.DecideReviewRequest, opts ...grpc.CallOption) (*enginev1.DecideReviewResponse, error)
	GetRunStats(ctx context.Context, in *enginev1.GetRunStatsRequest, opts ...grpc.CallOption) (*enginev1.GetRunStatsResponse, error)
}

var (
	runStatuses = map[enginev1.RunStatus]RunStatus{
		enginev1.RunStatus_RUN_STATUS_QUEUED:    RunStatusQueued,
		enginev1.RunStatus_RUN_STATUS_RUNNING:   RunStatusRunning,
		enginev1.RunStatus_RUN_STATUS_RETRYING:  RunStatusRetrying,
		enginev1.RunStatus_RUN_STATUS_SUSPENDED: RunStatusSuspended,
		enginev1.RunStatus_RUN_STATUS_SUCCEEDED: RunStatusSucceeded,
		enginev1.RunStatus_RUN_STATUS_FAILED:    RunStatusFailed,
		enginev1.RunStatus_RUN_STATUS_REJECTED:  RunStatusRejected,
		enginev1.RunStatus_RUN_STATUS_EXPIRED:   RunStatusExpired,
	}
	// A skipped step has no entry: the clients know these four, and find the
	// others in skippedSteps.
	stepStatuses = map[enginev1.StepStatus]RunStepStatus{
		enginev1.StepStatus_STEP_STATUS_RUNNING:   RunStepStatusRunning,
		enginev1.StepStatus_STEP_STATUS_RETRYING:  RunStepStatusRetrying,
		enginev1.StepStatus_STEP_STATUS_SUCCEEDED: RunStepStatusSucceeded,
		enginev1.StepStatus_STEP_STATUS_FAILED:    RunStepStatusFailed,
	}
)

// ListRuns implements GET /v1/workflows/{workflowId}/runs.
func (s *Server) ListRuns(ctx context.Context, request ListRunsRequestObject) (ListRunsResponseObject, error) {
	ctx, cancel := context.WithTimeout(ctx, s.runsTimeout)
	defer cancel()
	ask := &enginev1.ListRunsRequest{WorkflowId: uuid.UUID(request.WorkflowId).String()}
	if limit := request.Params.Limit; limit != nil {
		ask.Limit = int32(*limit) //nolint:gosec // G115: the contract bounds it to 100
	}
	if cursor := request.Params.Cursor; cursor != nil {
		if !utf8.ValidString(*cursor) {
			return nil, apperr.New(apperr.RequestInvalid, "The cursor is unreadable.")
		}
		ask.Cursor = *cursor
	}
	// engine lists nothing for a workflow that is not the caller's: the 404
	// comes from workflow.
	if _, err := s.workflows.Get(ctx, &workflowv1.GetRequest{WorkflowId: ask.GetWorkflowId()}); err != nil {
		return nil, err
	}
	res, err := s.runs.ListRuns(ctx, ask)
	if err != nil {
		return nil, err
	}

	described, err := describe(ctx, s, res.GetRuns())
	if err != nil {
		return nil, err
	}
	page := RunPage{Items: []Run{}}
	for _, run := range res.GetRuns() {
		version, ok := described[run.GetWorkflowVersionId()]
		if !ok {
			// The workflow was deleted after it was read above.
			return nil, apperr.New(apperr.WorkflowNotFound, "No such workflow.")
		}
		item, err := runBody(run, version)
		if err != nil {
			return nil, err
		}
		page.Items = append(page.Items, item)
	}
	if next := res.GetNextCursor(); next != "" {
		page.NextCursor = &next
	}
	id := requestid.FromContext(ctx)
	return ListRuns200JSONResponse{Body: page, Headers: ListRuns200ResponseHeaders{XRequestID: &id}}, nil
}

// GetRun implements GET /v1/runs/{runId}.
func (s *Server) GetRun(ctx context.Context, request GetRunRequestObject) (GetRunResponseObject, error) {
	ctx, cancel := context.WithTimeout(ctx, s.runsTimeout)
	defer cancel()
	res, err := s.runs.GetRun(ctx, &enginev1.GetRunRequest{RunId: uuid.UUID(request.RunId).String()})
	if err != nil {
		return nil, err
	}
	run := res.GetRun()
	described, err := describe(ctx, s, []*enginev1.Run{run})
	if err != nil {
		return nil, err
	}
	version, ok := described[run.GetWorkflowVersionId()]
	if !ok {
		// The graph went with its workflow: the run can no longer be shown.
		return nil, apperr.New(apperr.RunNotFound, "No such run.")
	}
	body, err := runBody(run, version)
	if err != nil {
		return nil, err
	}
	steps, err := stepBodies(run.GetSteps(), version.GetNodes())
	if err != nil {
		return nil, fmt.Errorf("run %s: %w", run.GetId(), err)
	}
	if body.ReplayRunId, err = optionalUUID(run.GetReplayRunId()); err != nil {
		return nil, fmt.Errorf("run %s replayed by %q: %w", run.GetId(), run.GetReplayRunId(), err)
	}
	received, skipped := run.GetTriggerOutputs().AsMap(), skippedSteps(run, version.GetNodes())
	body.Steps, body.SkippedSteps, body.TriggerOutputs = &steps, &skipped, &received
	encoded, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("run %s: %w", run.GetId(), err)
	}
	etag := fmt.Sprintf(`"%x"`, crypto.Digest(encoded))
	id := requestid.FromContext(ctx)
	if known := request.Params.IfNoneMatch; known != nil && matches(*known, etag) {
		return GetRun304Response{Headers: GetRun304ResponseHeaders{ETag: etag, XRequestID: &id}}, nil
	}
	return GetRun200JSONResponse{Body: body, Headers: GetRun200ResponseHeaders{ETag: etag, XRequestID: &id}}, nil
}

// executed is what ran one version of a workflow.
type executed interface{ GetWorkflowVersionId() string }

// describe reads the versions that runs executed in one call, by identifier. A
// version whose workflow was deleted is missing.
func describe[E executed](ctx context.Context, s *Server, runs []E) (map[string]*workflowv1.VersionDescription, error) {
	ask := &workflowv1.DescribeVersionsRequest{}
	for _, run := range runs {
		if id := run.GetWorkflowVersionId(); !slices.Contains(ask.GetVersionIds(), id) {
			ask.VersionIds = append(ask.VersionIds, id)
		}
	}
	described := map[string]*workflowv1.VersionDescription{}
	if len(ask.GetVersionIds()) == 0 {
		return described, nil
	}
	res, err := s.workflows.DescribeVersions(ctx, ask)
	if err != nil {
		return nil, err
	}
	for _, version := range res.GetVersions() {
		described[version.GetVersionId()] = version
	}
	return described, nil
}

// runBody is a run without its steps, described by the version it executed.
func runBody(run *enginev1.Run, version *workflowv1.VersionDescription) (Run, error) {
	summary, err := summaryBody(run, version)
	if err != nil {
		return Run{}, err
	}
	return Run{
		Id: summary.Id, WorkflowId: summary.WorkflowId, WorkflowName: summary.WorkflowName, WorkflowVersion: int(version.GetVersion()),
		Status: summary.Status, CreatedAt: summary.CreatedAt, StartedAt: summary.StartedAt, FinishedAt: summary.FinishedAt,
		DurationMs: summary.DurationMs, NextRetryAt: summary.NextRetryAt, FailedNodeId: summary.FailedNodeId,
		LastNodeId: summary.LastNodeId, ErrorCode: summary.ErrorCode, NothingToDo: summary.NothingToDo, Nodes: summary.Nodes,
		ReplayOf: summary.ReplayOf,
	}, nil
}

// stepBodies describes each step with its node of the version that the run
// executed.
func stepBodies(steps []*enginev1.Step, described []*workflowv1.NodeDescription) ([]RunStep, error) {
	nodes := make(map[string]*workflowv1.NodeDescription, len(described))
	for _, n := range described {
		nodes[n.GetId()] = n
	}
	bodies := []RunStep{}
	for _, step := range steps {
		if step.GetStatus() == enginev1.StepStatus_STEP_STATUS_SKIPPED {
			continue
		}
		status, ok := stepStatuses[step.GetStatus()]
		if !ok {
			return nil, fmt.Errorf("step %q with the unknown status %v", step.GetNodeId(), step.GetStatus())
		}
		node, ok := nodes[step.GetNodeId()]
		if !ok {
			// engine records a step whose node the version lacks
			// (step.node_not_found). The contract requires a kind, so it is
			// left out; the run still names it and its error.
			continue
		}
		kind, ok := keyOf(nodeKinds, node.GetKind())
		if !ok {
			return nil, fmt.Errorf("step %q of unknown kind %v", step.GetNodeId(), node.GetKind())
		}
		inputs, outputs := step.GetInputs().AsMap(), step.GetOutputs().AsMap()
		body := RunStep{
			NodeId: step.GetNodeId(), Kind: RunStepKind(kind), Status: status, Attempts: int(max(step.GetAttempt(), 1)),
			Inputs: &inputs, Outputs: &outputs,
			StartedAt: optionalTime(step.GetStartedAt()), FinishedAt: optionalTime(step.GetFinishedAt()),
		}
		if provider := node.GetProviderId(); provider != "" {
			body.ServiceId = &provider
		}
		if component := node.GetComponentId(); component != "" {
			body.ComponentId = &component
		}
		if step.GetReused() {
			reused := true
			body.Reused = &reused
		}
		if code := step.GetErrorCode(); code != "" {
			body.ErrorCode = &code
		}
		body.ErrorDetail, body.AttemptLog = errorDetail(step.GetFailure()), attemptLog(step.GetAttempts())
		if kind == NodeKindCondition {
			body.Branch = branchTaken(step.GetOutputs())
		}
		bodies = append(bodies, body)
	}
	return bodies, nil
}

// branchTaken reads the result a condition published; a condition that failed
// published none.
func branchTaken(outputs *structpb.Struct) *RunStepBranch {
	result, ok := outputs.GetFields()["result"].GetKind().(*structpb.Value_BoolValue)
	if !ok {
		return nil
	}
	branch := RunStepBranchFalse
	if result.BoolValue {
		branch = RunStepBranchTrue
	}
	return &branch
}

func optionalTime(t *timestamppb.Timestamp) *time.Time {
	if t == nil {
		return nil
	}
	at := t.AsTime()
	return &at
}
