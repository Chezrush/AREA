// Package grpcapi serves area.engine.v1.EngineService.
package grpcapi

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
	"uuid"

	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	"github.com/Chezrush/AREA/server/internal/engine/hooks"
	"github.com/Chezrush/AREA/server/internal/engine/ingest"
	"github.com/Chezrush/AREA/server/internal/engine/runs"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/authtoken"
)

const errorDomain = "area.engine"

// Server implements EngineService.
type Server struct {
	enginev1.UnimplementedEngineServiceServer
	ingest *ingest.Ingest
	hooks  *hooks.Store
	runs   *runs.Store
	logger *slog.Logger
}

// New returns the engine gRPC server.
func New(in *ingest.Ingest, hk *hooks.Store, rs *runs.Store, logger *slog.Logger) *Server {
	return &Server{ingest: in, hooks: hk, runs: rs, logger: logger}
}

// SetHook stores the desired state of a workflow's hook.
func (s *Server) SetHook(ctx context.Context, req *enginev1.SetHookRequest) (*enginev1.SetHookResponse, error) {
	d, err := desiredHook(req)
	if err != nil {
		return nil, apiError(apperr.RequestInvalid, err.Error())
	}
	id, applied, err := s.hooks.Set(ctx, d)
	if errors.Is(err, hooks.ErrNotFound) {
		s.logger.WarnContext(ctx, "set hook refused: another user's hook", slog.String("workflow_id", d.WorkflowID.String()))
		return nil, apiError(apperr.HookNotFound, "unknown hook")
	}
	if err != nil {
		s.logger.ErrorContext(ctx, "set hook failed", slog.String("workflow_id", d.WorkflowID.String()), slog.Any("error", err))
		return nil, apiError(apperr.EngineUnavailable, "hook not stored, retry later")
	}
	return &enginev1.SetHookResponse{HookId: id.String(), Applied: applied}, nil
}

func desiredHook(req *enginev1.SetHookRequest) (hooks.Desired, error) {
	d := hooks.Desired{
		Revision:      req.GetRevision(),
		Enabled:       req.GetEnabled(),
		TriggerNodeID: req.GetTriggerNodeId(),
		ProviderID:    req.GetProviderId(),
		TriggerID:     req.GetTriggerId(),
		Params:        req.GetParams().AsMap(),
	}
	ids := []struct {
		name  string
		value string
		dst   *uuid.UUID
	}{
		{"workflow_id", req.GetWorkflowId(), &d.WorkflowID},
		{"user_id", req.GetUserId(), &d.UserID},
		{"workflow_version_id", req.GetWorkflowVersionId(), &d.WorkflowVersionID},
	}
	for _, id := range ids {
		u, err := uuid.Parse(id.value)
		if err != nil || u == (uuid.UUID{}) {
			return d, fmt.Errorf("%s is not a UUID", id.name)
		}
		*id.dst = u
	}
	if c := req.GetConnectionId(); c != "" {
		u, err := uuid.Parse(c)
		if err != nil || u == (uuid.UUID{}) {
			return d, errors.New("connection_id is not a UUID")
		}
		d.ConnectionID = u
	}
	if d.Revision < 1 {
		return d, errors.New("revision must be at least 1")
	}
	for name, v := range map[string]string{"trigger_node_id": d.TriggerNodeID, "provider_id": d.ProviderID, "trigger_id": d.TriggerID} {
		if v == "" {
			return d, fmt.Errorf("%s is required", name)
		}
	}
	return d, nil
}

var statuses = map[ingest.Status]enginev1.EventStatus{
	ingest.Created:   enginev1.EventStatus_EVENT_STATUS_CREATED,
	ingest.Duplicate: enginev1.EventStatus_EVENT_STATUS_DUPLICATE,
	ingest.Ignored:   enginev1.EventStatus_EVENT_STATUS_IGNORED,
}

// RecordEvents stores pushed events of one hook (webhook path).
func (s *Server) RecordEvents(ctx context.Context, req *enginev1.RecordEventsRequest) (*enginev1.RecordEventsResponse, error) {
	hookID, err := uuid.Parse(req.GetHookId())
	if err != nil {
		return nil, apiError(apperr.HookInvalidID, "hook_id is not a UUID")
	}
	events := make([]ingest.Event, len(req.GetEvents()))
	for i, e := range req.GetEvents() {
		if e.GetOccurredAt() == nil {
			return nil, apiError(apperr.EventInvalid, "occurred_at is required")
		}
		events[i] = ingest.Event{ExternalID: e.GetExternalId(), OccurredAt: e.GetOccurredAt().AsTime(), Outputs: e.GetOutputs().AsMap()}
	}

	results, err := s.ingest.Record(ctx, hookID, events)
	switch {
	case errors.Is(err, ingest.ErrHookNotFound):
		return nil, apiError(apperr.HookNotFound, "unknown hook")
	case errors.Is(err, ingest.ErrInvalidEvent):
		return nil, apiError(apperr.EventInvalid, "external_id is required")
	case err != nil:
		s.logger.ErrorContext(ctx, "record events failed", slog.String("hook_id", hookID.String()), slog.Any("error", err))
		return nil, apiError(apperr.EngineUnavailable, "events not recorded, retry later")
	}

	resp := &enginev1.RecordEventsResponse{Results: make([]*enginev1.EventResult, len(results))}
	for i, r := range results {
		res := &enginev1.EventResult{ExternalId: r.ExternalID, Status: statuses[r.Status]}
		if r.Status == ingest.Created {
			res.RunId = r.RunID.String()
		}
		resp.Results[i] = res
	}
	return resp, nil
}

// ListRuns lists the caller's runs, newest first.
func (s *Server) ListRuns(ctx context.Context, req *enginev1.ListRunsRequest) (*enginev1.ListRunsResponse, error) {
	user, err := caller(ctx)
	if err != nil {
		return nil, err
	}
	f := runs.Filter{Limit: int(req.GetLimit()), Cursor: req.GetCursor()}
	if f.Limit == 0 {
		f.Limit = runs.DefaultLimit
	}
	if f.Limit < 1 || f.Limit > runs.MaxLimit {
		return nil, apiError(apperr.RequestInvalid, "limit must be between 1 and 100")
	}
	if id := req.GetWorkflowId(); id != "" {
		if f.WorkflowID, err = uuid.Parse(id); err != nil {
			return nil, apiError(apperr.RequestInvalid, "workflow_id is not a UUID")
		}
	}

	list, next, err := s.runs.List(ctx, user, f)
	switch {
	case errors.Is(err, runs.ErrInvalidCursor):
		return nil, apiError(apperr.RequestInvalid, "cursor is invalid")
	case err != nil:
		s.logger.ErrorContext(ctx, "list runs failed", slog.Any("error", err))
		return nil, apiError(apperr.EngineUnavailable, "runs not read, retry later")
	}
	resp := &enginev1.ListRunsResponse{Runs: make([]*enginev1.Run, len(list)), NextCursor: next}
	for i, r := range list {
		if resp.Runs[i], err = runProto(r); err != nil {
			return nil, s.unreadable(ctx, r.ID, err)
		}
		// GetRun gives them: see the proto.
		resp.Runs[i].TriggerOutputs = nil
	}
	return resp, nil
}

// GetRun returns one of the caller's runs with its steps.
func (s *Server) GetRun(ctx context.Context, req *enginev1.GetRunRequest) (*enginev1.GetRunResponse, error) {
	user, err := caller(ctx)
	if err != nil {
		return nil, err
	}
	runID, err := uuid.Parse(req.GetRunId())
	if err != nil {
		return nil, apiError(apperr.RunNotFound, "no such run")
	}
	r, err := s.runs.Get(ctx, user, runID)
	switch {
	case errors.Is(err, runs.ErrNotFound):
		return nil, apiError(apperr.RunNotFound, "no such run")
	case err != nil:
		s.logger.ErrorContext(ctx, "get run failed", slog.String("run_id", runID.String()), slog.Any("error", err))
		return nil, apiError(apperr.EngineUnavailable, "run not read, retry later")
	}
	pb, err := runProto(r)
	if err != nil {
		return nil, s.unreadable(ctx, r.ID, err)
	}
	return &enginev1.GetRunResponse{Run: pb}, nil
}

// caller is the user of the gateway token; the interceptor refuses a call
// without one, so its absence is a bug.
func caller(ctx context.Context) (uuid.UUID, error) {
	id, ok := authtoken.User(ctx)
	if !ok {
		return uuid.UUID{}, apiError(apperr.AuthUnauthenticated, "no user")
	}
	u, err := uuid.Parse(id)
	if err != nil {
		return uuid.UUID{}, apiError(apperr.AuthUnauthenticated, "no user")
	}
	return u, nil
}

func (s *Server) unreadable(ctx context.Context, runID uuid.UUID, err error) error {
	s.logger.ErrorContext(ctx, "run not readable", slog.String("run_id", runID.String()), slog.Any("error", err))
	return apiError(apperr.ServerInternal, "run not readable")
}

var (
	runStatuses = map[string]enginev1.RunStatus{
		"queued":    enginev1.RunStatus_RUN_STATUS_QUEUED,
		"running":   enginev1.RunStatus_RUN_STATUS_RUNNING,
		"retrying":  enginev1.RunStatus_RUN_STATUS_RETRYING,
		"suspended": enginev1.RunStatus_RUN_STATUS_SUSPENDED,
		"succeeded": enginev1.RunStatus_RUN_STATUS_SUCCEEDED,
		"failed":    enginev1.RunStatus_RUN_STATUS_FAILED,
		"rejected":  enginev1.RunStatus_RUN_STATUS_REJECTED,
		"expired":   enginev1.RunStatus_RUN_STATUS_EXPIRED,
	}
	stepStatuses = map[string]enginev1.StepStatus{
		"running":   enginev1.StepStatus_STEP_STATUS_RUNNING,
		"retrying":  enginev1.StepStatus_STEP_STATUS_RETRYING,
		"succeeded": enginev1.StepStatus_STEP_STATUS_SUCCEEDED,
		"failed":    enginev1.StepStatus_STEP_STATUS_FAILED,
		"skipped":   enginev1.StepStatus_STEP_STATUS_SKIPPED,
	}
)

func runProto(r runs.Run) (*enginev1.Run, error) {
	outputs, err := structpb.NewStruct(r.TriggerOutputs)
	if err != nil {
		return nil, fmt.Errorf("trigger outputs: %w", err)
	}
	pb := &enginev1.Run{
		Id:                r.ID.String(),
		WorkflowId:        r.WorkflowID.String(),
		WorkflowVersionId: r.WorkflowVersionID.String(),
		Status:            runStatuses[r.Status],
		CreatedAt:         timestamppb.New(r.CreatedAt),
		StartedAt:         timestamp(r.StartedAt),
		FinishedAt:        timestamp(r.FinishedAt),
		TriggerOutputs:    outputs,
		ErrorCode:         r.ErrorCode,
		FailedNodeId:      r.FailedNodeID,
	}
	for _, st := range r.Steps {
		inputs, err := structpb.NewStruct(st.Inputs)
		if err != nil {
			return nil, fmt.Errorf("inputs of %s: %w", st.NodeID, err)
		}
		out, err := structpb.NewStruct(st.Outputs)
		if err != nil {
			return nil, fmt.Errorf("outputs of %s: %w", st.NodeID, err)
		}
		pb.Steps = append(pb.Steps, &enginev1.Step{
			NodeId:     st.NodeID,
			Status:     stepStatuses[st.Status],
			Attempt:    int32(st.Attempt), //nolint:gosec // G115: attempts are bounded by the queue
			StartedAt:  timestamp(st.StartedAt),
			FinishedAt: timestamp(st.FinishedAt),
			Inputs:     inputs,
			Outputs:    out,
			ErrorCode:  st.ErrorCode,
		})
	}
	return pb, nil
}

func timestamp(t *time.Time) *timestamppb.Timestamp {
	if t == nil {
		return nil
	}
	return timestamppb.New(*t)
}

// apiError is the gRPC error of this service for code.
func apiError(code apperr.Code, msg string) error {
	return apperr.ToGRPC(errorDomain, apperr.New(code, msg))
}
