package httpapi

import (
	"context"
	"fmt"
	"time"
	"unicode/utf8"
	"uuid"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/authtoken"
	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

// Runs is what the gateway asks engine about past runs.
type Runs interface {
	ListRuns(ctx context.Context, in *enginev1.ListRunsRequest, opts ...grpc.CallOption) (*enginev1.ListRunsResponse, error)
	GetRun(ctx context.Context, in *enginev1.GetRunRequest, opts ...grpc.CallOption) (*enginev1.GetRunResponse, error)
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
	// A skipped step has no entry: the API lists the nodes reached.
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
	current, err := s.workflows.Get(ctx, &workflowv1.GetRequest{WorkflowId: ask.GetWorkflowId()})
	if err != nil {
		return nil, err
	}
	res, err := s.runs.ListRuns(ctx, ask)
	if err != nil {
		return nil, err
	}

	workflow := current.GetWorkflow()
	versions := map[string]*workflowv1.WorkflowVersion{
		workflow.GetVersionId(): {Version: workflow.GetVersion(), Graph: workflow.GetGraph()},
	}
	page := RunPage{Items: []Run{}}
	for _, run := range res.GetRuns() {
		version, ok := versions[run.GetWorkflowVersionId()]
		if !ok {
			if version, err = s.version(ctx, run.GetWorkflowVersionId()); err != nil {
				return nil, err
			}
			versions[run.GetWorkflowVersionId()] = version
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
	version, err := s.version(ctx, run.GetWorkflowVersionId())
	if err != nil {
		// The graph went with its workflow: the run can no longer be shown.
		if apperr.From(err).Code == apperr.WorkflowNotFound {
			return nil, apperr.Wrap(apperr.RunNotFound, err, "No such run.")
		}
		return nil, err
	}
	body, err := runBody(run, version)
	if err != nil {
		return nil, err
	}
	steps, err := stepBodies(run.GetSteps(), version.GetGraph())
	if err != nil {
		return nil, fmt.Errorf("run %s: %w", run.GetId(), err)
	}
	body.Steps = &steps
	id := requestid.FromContext(ctx)
	return GetRun200JSONResponse{Body: body, Headers: GetRun200ResponseHeaders{XRequestID: &id}}, nil
}

// version reads one workflow version of the caller.
func (s *Server) version(ctx context.Context, versionID string) (*workflowv1.WorkflowVersion, error) {
	user, _ := authtoken.User(ctx)
	res, err := s.workflows.GetVersion(ctx, &workflowv1.GetVersionRequest{UserId: user, VersionId: versionID})
	if err != nil {
		return nil, err
	}
	return res.GetVersion(), nil
}

// runBody is a run without its steps.
func runBody(run *enginev1.Run, version *workflowv1.WorkflowVersion) (Run, error) {
	id, err := uuid.Parse(run.GetId())
	if err != nil {
		return Run{}, fmt.Errorf("engine sent the run id %q: %w", run.GetId(), err)
	}
	workflowID, err := uuid.Parse(run.GetWorkflowId())
	if err != nil {
		return Run{}, fmt.Errorf("run %s of the workflow id %q: %w", run.GetId(), run.GetWorkflowId(), err)
	}
	status, ok := runStatuses[run.GetStatus()]
	if !ok {
		return Run{}, fmt.Errorf("run %s with the unknown status %v", run.GetId(), run.GetStatus())
	}
	body := Run{
		Id: [16]byte(id), WorkflowId: [16]byte(workflowID), WorkflowVersion: int(version.GetVersion()), Status: status,
		CreatedAt: run.GetCreatedAt().AsTime(), StartedAt: optionalTime(run.GetStartedAt()), FinishedAt: optionalTime(run.GetFinishedAt()),
	}
	if node := run.GetFailedNodeId(); node != "" {
		body.FailedNodeId = &node
	}
	if code := run.GetErrorCode(); code != "" {
		body.ErrorCode = &code
	}
	return body, nil
}

// stepBodies describes each step with its node of graph, the one the run
// executed.
func stepBodies(steps []*enginev1.Step, graph *workflowv1.Graph) ([]RunStep, error) {
	nodes := make(map[string]*workflowv1.Node, len(graph.GetNodes()))
	for _, n := range graph.GetNodes() {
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
		if code := step.GetErrorCode(); code != "" {
			body.ErrorCode = &code
		}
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
