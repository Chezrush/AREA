package grpcapi

import (
	"context"
	"errors"
	"log/slog"
	"uuid"

	"google.golang.org/protobuf/types/known/timestamppb"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	"github.com/Chezrush/AREA/server/internal/engine/runs"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

var (
	reviewStatuses = map[string]enginev1.ReviewStatus{
		"pending":  enginev1.ReviewStatus_REVIEW_STATUS_PENDING,
		"approved": enginev1.ReviewStatus_REVIEW_STATUS_APPROVED,
		"rejected": enginev1.ReviewStatus_REVIEW_STATUS_REJECTED,
		"expired":  enginev1.ReviewStatus_REVIEW_STATUS_EXPIRED,
	}
	reviewTimeouts = map[string]enginev1.ReviewTimeout{
		"expired":  enginev1.ReviewTimeout_REVIEW_TIMEOUT_EXPIRED,
		"rejected": enginev1.ReviewTimeout_REVIEW_TIMEOUT_REJECTED,
		"approved": enginev1.ReviewTimeout_REVIEW_TIMEOUT_APPROVED,
	}
)

// ListReviews lists the caller's reviews that wait, or those already decided.
func (s *Server) ListReviews(ctx context.Context, req *enginev1.ListReviewsRequest) (*enginev1.ListReviewsResponse, error) {
	user, err := caller(ctx)
	if err != nil {
		return nil, err
	}
	limit, err := pageLimit(req.GetLimit())
	if err != nil {
		return nil, apiError(apperr.RequestInvalid, err.Error())
	}
	list, next, err := s.runs.Reviews(ctx, user, limit, req.GetCursor(), req.GetDecided())
	switch {
	case errors.Is(err, runs.ErrInvalidCursor):
		return nil, apiError(apperr.RequestInvalid, "cursor is invalid")
	case err != nil:
		s.logger.ErrorContext(ctx, "list reviews failed", slog.Any("error", err))
		return nil, apiError(apperr.EngineUnavailable, "reviews not read, retry later")
	}
	resp := &enginev1.ListReviewsResponse{Reviews: make([]*enginev1.Review, len(list)), NextCursor: next}
	for i, review := range list {
		resp.Reviews[i] = reviewProto(review)
	}
	return resp, nil
}

// GetReview returns one of the caller's reviews with its whole value.
func (s *Server) GetReview(ctx context.Context, req *enginev1.GetReviewRequest) (*enginev1.GetReviewResponse, error) {
	user, err := caller(ctx)
	if err != nil {
		return nil, err
	}
	id, err := uuid.Parse(req.GetReviewId())
	if err != nil {
		return nil, apiError(apperr.ReviewNotFound, "no such review")
	}
	review, err := s.runs.Review(ctx, user, id)
	switch {
	case errors.Is(err, runs.ErrNoReview):
		return nil, apiError(apperr.ReviewNotFound, "no such review")
	case err != nil:
		s.logger.ErrorContext(ctx, "get review failed", slog.String("review_id", id.String()), slog.Any("error", err))
		return nil, apiError(apperr.EngineUnavailable, "review not read, retry later")
	}
	return &enginev1.GetReviewResponse{Review: reviewProto(review)}, nil
}

func reviewProto(r runs.HumanReview) *enginev1.Review {
	return &enginev1.Review{
		Id: r.ID.String(), RunId: r.RunID.String(), WorkflowId: r.WorkflowID.String(), WorkflowVersionId: r.WorkflowVersionID.String(),
		NodeId: r.NodeID, Status: reviewStatuses[r.Status], Value: r.Value, ValueTruncated: r.Truncated, OnTimeout: reviewTimeouts[r.OnTimeout],
		CreatedAt: timestamppb.New(r.CreatedAt), ExpiresAt: timestamppb.New(r.ExpiresAt), DecidedAt: timestamp(r.DecidedAt),
	}
}
