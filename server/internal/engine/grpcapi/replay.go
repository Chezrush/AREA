package grpcapi

import (
	"context"
	"errors"
	"log/slog"
	"uuid"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	"github.com/Chezrush/AREA/server/internal/engine/ingest"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// ReplayRun starts a failed run of the caller again from its failed node.
func (s *Server) ReplayRun(ctx context.Context, req *enginev1.ReplayRunRequest) (*enginev1.ReplayRunResponse, error) {
	user, err := caller(ctx)
	if err != nil {
		return nil, err
	}
	key := req.GetIdempotencyKey()
	if err := checkKey(key); err != nil {
		return nil, err
	}
	runID, err := uuid.Parse(req.GetRunId())
	if err != nil {
		return nil, apiError(apperr.RunNotFound, "no such run")
	}
	id, err := s.ingest.Replay(ctx, ingest.Replay{UserID: user, RunID: runID, Key: key})
	switch {
	case errors.Is(err, ingest.ErrRunNotFound):
		return nil, apiError(apperr.RunNotFound, "no such run")
	case errors.Is(err, ingest.ErrNotReplayable):
		return nil, apiError(apperr.RunNotReplayable, "only a failed run can be replayed")
	case errors.Is(err, ingest.ErrAlreadyReplayed):
		return nil, apiError(apperr.RunAlreadyReplayed, "the run was already replayed")
	case err != nil:
		s.logger.ErrorContext(ctx, "replay run failed", slog.String("run_id", runID.String()), slog.Any("error", err))
		return nil, apiError(apperr.EngineUnavailable, "run not replayed, retry later")
	}
	return &enginev1.ReplayRunResponse{RunId: id.String()}, nil
}
