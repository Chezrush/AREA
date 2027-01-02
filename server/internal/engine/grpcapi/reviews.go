package grpcapi

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"unicode/utf8"
	"uuid"

	"google.golang.org/protobuf/types/known/timestamppb"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	"github.com/Chezrush/AREA/server/internal/engine/runs"
	"github.com/Chezrush/AREA/server/internal/engine/step"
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

// maxEditedValue is the length of a value that the user types, in characters.
const maxEditedValue = 10000

// DecideReview approves or refuses one of the caller's reviews.
func (s *Server) DecideReview(ctx context.Context, req *enginev1.DecideReviewRequest) (*enginev1.DecideReviewResponse, error) {
	user, err := caller(ctx)
	if err != nil {
		return nil, err
	}
	id, err := uuid.Parse(req.GetReviewId())
	if err != nil {
		return nil, apiError(apperr.ReviewNotFound, "no such review")
	}
	answer := step.Answer{UserID: user, ReviewID: id}
	switch req.GetDecision() {
	case enginev1.ReviewDecision_REVIEW_DECISION_APPROVE:
		answer.Approve, answer.EditedValue = true, req.EditedValue
	case enginev1.ReviewDecision_REVIEW_DECISION_REJECT:
	default:
		return nil, apiError(apperr.RequestInvalid, "decision is required")
	}
	if err := checkEditedValue(answer.EditedValue); err != nil {
		return nil, apperr.ToGRPC(errorDomain, err)
	}
	err = s.reviews.Decide(ctx, answer)
	switch {
	case errors.Is(err, step.ErrReviewNotFound):
		return nil, apiError(apperr.ReviewNotFound, "no such review")
	case errors.Is(err, step.ErrReviewDecided):
		return nil, apiError(apperr.ReviewAlreadyDecided, "the review already has the other decision")
	case errors.Is(err, step.ErrReviewExpired):
		return nil, apiError(apperr.ReviewExpired, "the review can no longer be answered")
	case err != nil:
		s.logger.ErrorContext(ctx, "decide review failed", slog.String("review_id", id.String()), slog.Any("error", err))
		return nil, apiError(apperr.EngineUnavailable, "review not decided, retry later")
	}
	decided, err := s.GetReview(ctx, &enginev1.GetReviewRequest{ReviewId: req.GetReviewId()})
	if err != nil {
		return nil, err
	}
	return &enginev1.DecideReviewResponse{Review: decided.GetReview()}, nil
}

// checkEditedValue refuses a text that the next steps could not use, or that
// the database cannot store (NUL).
func checkEditedValue(value *string) error {
	const pointer = "/value"
	switch {
	case value == nil:
		return nil
	case strings.TrimSpace(*value) == "":
		return apperr.Invalid(apperr.Field{Pointer: pointer, Code: apperr.ValidationRequired, Message: "The value is empty. Reject the review to send nothing."})
	case utf8.RuneCountInString(*value) > maxEditedValue:
		return apperr.Invalid(apperr.Field{Pointer: pointer, Code: apperr.ValidationTooLong, Message: "The value has over 10,000 characters."})
	case strings.ContainsRune(*value, 0):
		return apperr.Invalid(apperr.Field{Pointer: pointer, Code: apperr.ValidationInvalid, Message: "The value has a character that cannot be stored."})
	}
	return nil
}

func reviewProto(r runs.HumanReview) *enginev1.Review {
	return &enginev1.Review{
		Id: r.ID.String(), RunId: r.RunID.String(), WorkflowId: r.WorkflowID.String(), WorkflowVersionId: r.WorkflowVersionID.String(),
		NodeId: r.NodeID, Status: reviewStatuses[r.Status], Value: r.Value, EditedValue: r.EditedValue, ValueTruncated: r.Truncated, OnTimeout: reviewTimeouts[r.OnTimeout],
		CreatedAt: timestamppb.New(r.CreatedAt), ExpiresAt: timestamppb.New(r.ExpiresAt), DecidedAt: timestamp(r.DecidedAt), TimedOut: r.TimedOut,
	}
}
