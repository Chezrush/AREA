package grpcapi

import (
	"context"
	"errors"
	"log/slog"
	"uuid"

	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	"github.com/Chezrush/AREA/server/internal/engine/runs"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// ListDeadLetters lists the caller's failed runs that the store keeps.
func (s *Server) ListDeadLetters(ctx context.Context, req *enginev1.ListDeadLettersRequest) (*enginev1.ListDeadLettersResponse, error) {
	user, err := caller(ctx)
	if err != nil {
		return nil, err
	}
	limit, err := pageLimit(req.GetLimit())
	if err != nil {
		return nil, apiError(apperr.RequestInvalid, err.Error())
	}
	list, next, err := s.runs.DeadLetters(ctx, user, limit, req.GetCursor(), req.Replayed)
	switch {
	case errors.Is(err, runs.ErrInvalidCursor):
		return nil, apiError(apperr.RequestInvalid, "cursor is invalid")
	case err != nil:
		s.logger.ErrorContext(ctx, "list dead letters failed", slog.Any("error", err))
		return nil, apiError(apperr.EngineUnavailable, "dead letters not read, retry later")
	}
	resp := &enginev1.ListDeadLettersResponse{DeadLetters: make([]*enginev1.DeadLetter, len(list)), NextCursor: next}
	for i, letter := range list {
		resp.DeadLetters[i] = deadLetterProto(letter)
	}
	return resp, nil
}

// GetDeadLetter returns one of the caller's dead letters with its inputs.
func (s *Server) GetDeadLetter(ctx context.Context, req *enginev1.GetDeadLetterRequest) (*enginev1.GetDeadLetterResponse, error) {
	user, err := caller(ctx)
	if err != nil {
		return nil, err
	}
	id, err := uuid.Parse(req.GetDeadLetterId())
	if err != nil {
		return nil, apiError(apperr.DeadLetterNotFound, "no such dead letter")
	}
	letter, err := s.runs.DeadLetter(ctx, user, id)
	switch {
	case errors.Is(err, runs.ErrNoDeadLetter):
		return nil, apiError(apperr.DeadLetterNotFound, "no such dead letter")
	case err != nil:
		s.logger.ErrorContext(ctx, "get dead letter failed", slog.String("dead_letter_id", id.String()), slog.Any("error", err))
		return nil, apiError(apperr.EngineUnavailable, "dead letter not read, retry later")
	}
	pb := deadLetterProto(letter)
	if pb.Inputs, err = structpb.NewStruct(letter.Inputs); err != nil {
		return nil, s.unreadable(ctx, letter.RunID, err)
	}
	return &enginev1.GetDeadLetterResponse{DeadLetter: pb}, nil
}

func deadLetterProto(d runs.DeadLetter) *enginev1.DeadLetter {
	return &enginev1.DeadLetter{
		Id: d.ID.String(), RunId: d.RunID.String(), WorkflowId: d.WorkflowID.String(), WorkflowVersionId: d.WorkflowVersionID.String(),
		NodeId: d.NodeID, Attempts: int32(d.Attempts), //nolint:gosec // G115: attempts are bounded by the queue
		ErrorCode: d.ErrorCode, Failure: failureProto(d.Failure), CreatedAt: timestamppb.New(d.CreatedAt),
		ReplayRunId: optionalID(d.ReplayRunID), ReplayedAt: timestamp(d.ReplayedAt),
	}
}
