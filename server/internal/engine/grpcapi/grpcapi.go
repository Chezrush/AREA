// Package grpcapi serves area.engine.v1.EngineService.
package grpcapi

import (
	"context"
	"errors"
	"log/slog"
	"uuid"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	"github.com/Chezrush/AREA/server/internal/engine/ingest"
)

const errorDomain = "area.engine"

// Server implements EngineService.
type Server struct {
	enginev1.UnimplementedEngineServiceServer
	ingest *ingest.Ingest
	logger *slog.Logger
}

// New returns the engine gRPC server.
func New(in *ingest.Ingest, logger *slog.Logger) *Server {
	return &Server{ingest: in, logger: logger}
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
		return nil, apiError(codes.InvalidArgument, "hook.invalid_id", "hook_id is not a UUID")
	}
	events := make([]ingest.Event, len(req.GetEvents()))
	for i, e := range req.GetEvents() {
		if e.GetOccurredAt() == nil {
			return nil, apiError(codes.InvalidArgument, "event.invalid", "occurred_at is required")
		}
		events[i] = ingest.Event{ExternalID: e.GetExternalId(), OccurredAt: e.GetOccurredAt().AsTime(), Outputs: e.GetOutputs().AsMap()}
	}

	results, err := s.ingest.Record(ctx, hookID, events)
	switch {
	case errors.Is(err, ingest.ErrHookNotFound):
		return nil, apiError(codes.NotFound, "hook.not_found", "unknown hook")
	case errors.Is(err, ingest.ErrInvalidEvent):
		return nil, apiError(codes.InvalidArgument, "event.invalid", "external_id is required")
	case err != nil:
		s.logger.ErrorContext(ctx, "record events failed", slog.String("hook_id", hookID.String()), slog.Any("error", err))
		return nil, apiError(codes.Unavailable, "engine.unavailable", "events not recorded, retry later")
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

// apiError is a gRPC status carrying the stable code as an ErrorInfo reason.
func apiError(code codes.Code, reason, msg string) error {
	st := status.New(code, msg)
	if withInfo, err := st.WithDetails(&errdetails.ErrorInfo{Reason: reason, Domain: errorDomain}); err == nil {
		st = withInfo
	}
	return st.Err()
}
