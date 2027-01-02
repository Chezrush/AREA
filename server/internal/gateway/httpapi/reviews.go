package httpapi

import (
	"context"
	"fmt"
	"slices"
	"unicode/utf8"
	"uuid"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

var (
	reviewStatuses = map[enginev1.ReviewStatus]ReviewStatus{
		enginev1.ReviewStatus_REVIEW_STATUS_PENDING:  ReviewStatusPending,
		enginev1.ReviewStatus_REVIEW_STATUS_APPROVED: ReviewStatusApproved,
		enginev1.ReviewStatus_REVIEW_STATUS_REJECTED: ReviewStatusRejected,
		enginev1.ReviewStatus_REVIEW_STATUS_EXPIRED:  ReviewStatusExpired,
	}
	reviewOutcomes = map[enginev1.ReviewTimeout]ReviewOnTimeout{
		enginev1.ReviewTimeout_REVIEW_TIMEOUT_EXPIRED:  ReviewOnTimeoutExpired,
		enginev1.ReviewTimeout_REVIEW_TIMEOUT_REJECTED: ReviewOnTimeoutRejected,
		enginev1.ReviewTimeout_REVIEW_TIMEOUT_APPROVED: ReviewOnTimeoutApproved,
	}
)

// ListReviews implements GET /v1/reviews.
func (s *Server) ListReviews(ctx context.Context, request ListReviewsRequestObject) (ListReviewsResponseObject, error) {
	ctx, cancel := context.WithTimeout(ctx, s.runsTimeout)
	defer cancel()
	ask := &enginev1.ListReviewsRequest{}
	if limit := request.Params.Limit; limit != nil {
		ask.Limit = int32(*limit) //nolint:gosec // G115: the contract bounds it to 100
	}
	if cursor := request.Params.Cursor; cursor != nil {
		if !utf8.ValidString(*cursor) {
			return nil, apperr.New(apperr.RequestInvalid, "The cursor is unreadable.")
		}
		ask.Cursor = *cursor
	}
	if status := request.Params.Status; status != nil {
		ask.Decided = *status == ListReviewsParamsStatusDecided
	}
	res, err := s.runs.ListReviews(ctx, ask)
	if err != nil {
		return nil, err
	}
	described, err := describe(ctx, s, res.GetReviews())
	if err != nil {
		return nil, err
	}
	page := ReviewPage{Items: make([]Review, len(res.GetReviews())), NextCursor: optionalString(res.GetNextCursor())}
	for i, review := range res.GetReviews() {
		if page.Items[i], err = reviewBody(review, described[review.GetWorkflowVersionId()]); err != nil {
			return nil, err
		}
	}
	id := requestid.FromContext(ctx)
	return ListReviews200JSONResponse{Body: page, Headers: ListReviews200ResponseHeaders{XRequestID: &id}}, nil
}

// GetReview implements GET /v1/reviews/{reviewId}.
func (s *Server) GetReview(ctx context.Context, request GetReviewRequestObject) (GetReviewResponseObject, error) {
	ctx, cancel := context.WithTimeout(ctx, s.runsTimeout)
	defer cancel()
	res, err := s.runs.GetReview(ctx, &enginev1.GetReviewRequest{ReviewId: uuid.UUID(request.ReviewId).String()})
	if err != nil {
		return nil, err
	}
	body, err := describedReview(ctx, s, res.GetReview())
	if err != nil {
		return nil, err
	}
	id := requestid.FromContext(ctx)
	return GetReview200JSONResponse{Body: body, Headers: GetReview200ResponseHeaders{XRequestID: &id}}, nil
}

// ApproveReview implements POST /v1/reviews/{reviewId}/approve.
func (s *Server) ApproveReview(ctx context.Context, request ApproveReviewRequestObject) (ApproveReviewResponseObject, error) {
	body, err := s.decideReview(ctx, &enginev1.DecideReviewRequest{
		ReviewId: uuid.UUID(request.ReviewId).String(), Decision: enginev1.ReviewDecision_REVIEW_DECISION_APPROVE, EditedValue: request.Body.Value,
	})
	if err != nil {
		return nil, err
	}
	id := requestid.FromContext(ctx)
	return ApproveReview200JSONResponse{Body: body, Headers: ApproveReview200ResponseHeaders{XRequestID: &id}}, nil
}

// RejectReview implements POST /v1/reviews/{reviewId}/reject.
func (s *Server) RejectReview(ctx context.Context, request RejectReviewRequestObject) (RejectReviewResponseObject, error) {
	body, err := s.decideReview(ctx, &enginev1.DecideReviewRequest{
		ReviewId: uuid.UUID(request.ReviewId).String(), Decision: enginev1.ReviewDecision_REVIEW_DECISION_REJECT,
	})
	if err != nil {
		return nil, err
	}
	id := requestid.FromContext(ctx)
	return RejectReview200JSONResponse{Body: body, Headers: RejectReview200ResponseHeaders{XRequestID: &id}}, nil
}

// decideReview answers a review for the web client only: the mobile one, which
// has a bearer session, lists the reviews and does not act on them.
func (s *Server) decideReview(ctx context.Context, ask *enginev1.DecideReviewRequest) (Review, error) {
	if given, _ := ctx.Value(credentialKey{}).(credential); !given.fromCookie {
		return Review{}, apperr.New(apperr.AuthForbidden, "A review is answered on the web client.")
	}
	ctx, cancel := context.WithTimeout(ctx, s.runsTimeout)
	defer cancel()
	res, err := s.runs.DecideReview(ctx, ask)
	if err != nil {
		return Review{}, err
	}
	return describedReview(ctx, s, res.GetReview())
}

// describedReview is the body of one review, with the names of its workflow.
func describedReview(ctx context.Context, s *Server, review *enginev1.Review) (Review, error) {
	described, err := describe(ctx, s, []*enginev1.Review{review})
	if err != nil {
		return Review{}, err
	}
	return reviewBody(review, described[review.GetWorkflowVersionId()])
}

// reviewBody describes a review. version is nil when its workflow was deleted.
func reviewBody(review *enginev1.Review, version *workflowv1.VersionDescription) (Review, error) {
	ids := make([]uuid.UUID, 3)
	for i, sent := range []string{review.GetId(), review.GetRunId(), review.GetWorkflowId()} {
		id, err := uuid.Parse(sent)
		if err != nil {
			return Review{}, fmt.Errorf("engine sent the review %q with the id %q: %w", review.GetId(), sent, err)
		}
		ids[i] = id
	}
	status, known := reviewStatuses[review.GetStatus()]
	outcome, bounded := reviewOutcomes[review.GetOnTimeout()]
	if !known || !bounded {
		return Review{}, fmt.Errorf("review %s with the unknown status %v or timeout %v", review.GetId(), review.GetStatus(), review.GetOnTimeout())
	}
	body := Review{
		Id: [16]byte(ids[0]), RunId: [16]byte(ids[1]), WorkflowId: [16]byte(ids[2]),
		NodeId: review.GetNodeId(), Status: status, Value: review.GetValue(), ValueTruncated: review.GetValueTruncated(), OnTimeout: outcome,
		EditedValue: optionalString(review.GetEditedValue()),
		CreatedAt:   review.GetCreatedAt().AsTime(), ExpiresAt: review.GetExpiresAt().AsTime(), DecidedAt: optionalTime(review.GetDecidedAt()),
	}
	if review.GetDecidedAt() != nil {
		by := ReviewDecidedByUser
		if review.GetTimedOut() {
			by = ReviewDecidedByTimeout
		}
		body.DecidedBy = &by
	}
	if version == nil {
		return body, nil
	}
	name, number := version.GetWorkflowName(), int(version.GetVersion())
	body.WorkflowName, body.WorkflowVersion = &name, &number
	if next := nodeAfter(version.GetNodes(), review.GetNodeId()); next != nil {
		node, err := nodeBody(next)
		if err != nil {
			return Review{}, fmt.Errorf("review %s: %w", review.GetId(), err)
		}
		body.Next = &node
	}
	return body, nil
}

// nodeAfter is the node that runs after the review id. nodes are in the order
// they run, and a review is never the last of its branch.
func nodeAfter(nodes []*workflowv1.NodeDescription, id string) *workflowv1.NodeDescription {
	at := slices.IndexFunc(nodes, func(n *workflowv1.NodeDescription) bool { return n.GetId() == id })
	if at < 0 || at+1 == len(nodes) {
		return nil
	}
	return nodes[at+1]
}
