package httpapi

import (
	"context"
	"fmt"
	"unicode/utf8"
	"uuid"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

// ReplayRun implements POST /v1/runs/{runId}/replay.
func (s *Server) ReplayRun(ctx context.Context, request ReplayRunRequestObject) (ReplayRunResponseObject, error) {
	if err := s.auth.allowRun(ctx); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, s.runsTimeout)
	defer cancel()
	res, err := s.runs.GetRun(ctx, &enginev1.GetRunRequest{RunId: uuid.UUID(request.RunId).String()})
	if err != nil {
		return nil, err
	}
	replay, err := replayOf(ctx, s, res.GetRun().GetId(), res.GetRun(), request.Params.IdempotencyKey)
	if err != nil {
		return nil, err
	}
	id := requestid.FromContext(ctx)
	return ReplayRun202JSONResponse{
		Body: RunStarted{RunId: [16]byte(replay)},
		// Relative to /v1/runs/{runId}/replay, so it holds behind any prefix.
		Headers: ReplayRun202ResponseHeaders{XRequestID: &id, Location: "../" + replay.String()},
	}, nil
}

// ReplayDeadLetter implements POST /v1/dead-letters/{deadLetterId}/replay.
func (s *Server) ReplayDeadLetter(ctx context.Context, request ReplayDeadLetterRequestObject) (ReplayDeadLetterResponseObject, error) {
	if err := s.auth.allowRun(ctx); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, s.runsTimeout)
	defer cancel()
	res, err := s.runs.GetDeadLetter(ctx, &enginev1.GetDeadLetterRequest{DeadLetterId: uuid.UUID(request.DeadLetterId).String()})
	if err != nil {
		return nil, err
	}
	replay, err := replayOf(ctx, s, res.GetDeadLetter().GetRunId(), res.GetDeadLetter(), request.Params.IdempotencyKey)
	if err != nil {
		return nil, err
	}
	id := requestid.FromContext(ctx)
	return ReplayDeadLetter202JSONResponse{
		Body: RunStarted{RunId: [16]byte(replay)},
		// Relative to /v1/dead-letters/{deadLetterId}/replay.
		Headers: ReplayDeadLetter202ResponseHeaders{XRequestID: &id, Location: "../../runs/" + replay.String()},
	}, nil
}

// replayOf asks engine to replay a run, unless the workflow it executed was
// deleted: its graph is gone, and the replay could only fail.
func replayOf[E executed](ctx context.Context, s *Server, runID string, ran E, key *string) (uuid.UUID, error) {
	ask := &enginev1.ReplayRunRequest{RunId: runID}
	if key != nil {
		// A header may hold any byte, a protobuf string only UTF-8.
		if !utf8.ValidString(*key) {
			return uuid.UUID{}, apperr.New(apperr.RequestInvalid, "The Idempotency-Key header is not UTF-8.")
		}
		ask.IdempotencyKey = *key
	}
	described, err := describe(ctx, s, []E{ran})
	if err != nil {
		return uuid.UUID{}, err
	}
	if _, ok := described[ran.GetWorkflowVersionId()]; !ok {
		return uuid.UUID{}, apperr.New(apperr.RunNotReplayable, "The workflow of this run was deleted.")
	}
	res, err := s.runs.ReplayRun(ctx, ask)
	if err != nil {
		return uuid.UUID{}, err
	}
	replay, err := uuid.Parse(res.GetRunId())
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("engine sent the run id %q: %w", res.GetRunId(), err)
	}
	return replay, nil
}
