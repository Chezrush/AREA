// Package grpcapi serves area.engine.v1.EngineService.
package grpcapi

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"uuid"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	"github.com/Chezrush/AREA/server/internal/engine/hooks"
	"github.com/Chezrush/AREA/server/internal/engine/ingest"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

const errorDomain = "area.engine"

// Server implements EngineService.
type Server struct {
	enginev1.UnimplementedEngineServiceServer
	ingest *ingest.Ingest
	hooks  *hooks.Store
	logger *slog.Logger
}

// New returns the engine gRPC server.
func New(in *ingest.Ingest, hk *hooks.Store, logger *slog.Logger) *Server {
	return &Server{ingest: in, hooks: hk, logger: logger}
}

// SetHook stores the desired state of a workflow's hook.
func (s *Server) SetHook(ctx context.Context, req *enginev1.SetHookRequest) (*enginev1.SetHookResponse, error) {
	d, err := desiredHook(req)
	if err != nil {
		return nil, apiError(apperr.RequestInvalid, err.Error())
	}
	id, applied, err := s.hooks.Set(ctx, d)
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

// apiError is the gRPC error of this service for code.
func apiError(code apperr.Code, msg string) error {
	return apperr.ToGRPC(errorDomain, apperr.New(code, msg))
}
