package grpcapi_test

import (
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"
	"uuid"

	"google.golang.org/grpc/codes"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	"github.com/Chezrush/AREA/server/internal/engine/grpcapi"
	"github.com/Chezrush/AREA/server/internal/engine/runs"
	"github.com/Chezrush/AREA/server/internal/engine/step"
	"github.com/Chezrush/AREA/server/internal/engine/store/storetest"
	"github.com/Chezrush/AREA/server/internal/platform/authtoken"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
	"github.com/Chezrush/AREA/server/internal/platform/queue"
	"github.com/Chezrush/AREA/server/internal/platform/queue/riverq"
)

func TestReviews(t *testing.T) {
	ctx := context.Background()
	pool := storetest.NewPool(t)
	srv := grpcapi.New(nil, nil, runs.New(pool, clock.System{}), nil, slog.New(slog.DiscardHandler))
	user, run := uuid.NewV7(), uuid.NewV7()
	long := strings.Repeat("é", 1001)
	for _, statement := range []string{
		`INSERT INTO hooks (id, workflow_id, revision, user_id, workflow_version_id, trigger_node_id, provider_id, trigger_id, connection_id, enabled, poll_interval, next_poll_at)
SELECT $1::uuid, $1, 1, $2::uuid, $1, 'trigger', 'github', 'new_issue', $1, true, interval '1 minute', now() WHERE $3::text <> ''`,
		`INSERT INTO hook_events (id, hook_id, external_id, occurred_at) SELECT $1::uuid, $1, 'e', now() WHERE $2::uuid IS NOT NULL AND $3::text <> ''`,
		`INSERT INTO runs (id, workflow_id, workflow_version_id, user_id, hook_event_id, status) SELECT $1::uuid, $1, $1, $2::uuid, $1, 'suspended' WHERE $3::text <> ''`,
		`INSERT INTO run_steps (id, run_id, node_id) SELECT gen_random_uuid(), $1::uuid, node FROM unnest(ARRAY['long', 'soon', 'first', 'last']) node WHERE $2::uuid IS NOT NULL AND $3::text <> ''`,
		`INSERT INTO reviews (id, run_id, user_id, node_id, next_node_id, status, value, edited_value, on_timeout, created_at, expires_at, timed_out, decided_at)
SELECT gen_random_uuid(), $1::uuid, $2::uuid, v.node, 'n', v.status, v.value, CASE v.node WHEN 'first' THEN $3::text END, v.on_timeout, '2026-12-31T08:00Z', v.expires_at::timestamptz, v.status = 'expired', v.decided_at::timestamptz
FROM (VALUES ('long', 'pending', $3::text, 'expired', '2026-12-31T10:00Z', NULL),
             ('soon', 'pending', 'Draft', 'approved', '2026-12-31T09:00Z', NULL),
             ('first', 'approved', 'A', 'rejected', '2026-12-31T09:00Z', '2026-12-31T08:10Z'),
             ('last', 'expired', 'B', 'expired', '2026-12-31T08:05Z', '2026-12-31T08:20Z')) v (node, status, value, on_timeout, expires_at, decided_at)`,
	} {
		if _, err := pool.Exec(ctx, statement, run.String(), user.String(), long); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}
	mine, stranger := authtoken.WithUser(ctx, user.String()), authtoken.WithUser(ctx, uuid.NewV7().String())

	found := map[string]*enginev1.Review{}
	for decided, want := range map[bool][]string{false: {"soon", "long"}, true: {"last", "first"}} {
		var got []string
		for cursor, pages := "", 0; pages == 0 || cursor != ""; pages++ {
			page, err := srv.ListReviews(mine, &enginev1.ListReviewsRequest{Limit: 1, Cursor: cursor, Decided: decided})
			if err != nil {
				t.Fatal(err)
			}
			for _, r := range page.GetReviews() {
				got, found[r.GetNodeId()] = append(got, r.GetNodeId()), r
			}
			cursor = page.GetNextCursor()
		}
		if strings.Join(got, " ") != strings.Join(want, " ") {
			t.Errorf("decided=%t: %q, want %q", decided, got, want)
		}
	}
	soon := found["soon"]
	if soon.GetRunId() != run.String() || soon.GetWorkflowId() != run.String() || soon.GetWorkflowVersionId() != run.String() ||
		soon.GetStatus() != enginev1.ReviewStatus_REVIEW_STATUS_PENDING || soon.GetValue() != "Draft" || soon.GetValueTruncated() ||
		soon.GetOnTimeout() != enginev1.ReviewTimeout_REVIEW_TIMEOUT_APPROVED || soon.GetDecidedAt() != nil ||
		!soon.GetExpiresAt().AsTime().Equal(time.Date(2026, 12, 31, 9, 0, 0, 0, time.UTC)) {
		t.Errorf("review = %v", soon)
	}
	if r := found["last"]; r.GetStatus() != enginev1.ReviewStatus_REVIEW_STATUS_EXPIRED || r.GetDecidedAt() == nil || !r.GetTimedOut() || found["first"].GetTimedOut() {
		t.Errorf("review = %v", r)
	}
	if r := found["first"]; r.GetValue() != "A" || r.GetEditedValue() != strings.Repeat("é", 1000) || !r.GetValueTruncated() {
		t.Errorf("edited value of %d bytes, truncated %t, want 1000 characters", len(r.GetEditedValue()), r.GetValueTruncated())
	}
	if edited, err := srv.GetReview(mine, &enginev1.GetReviewRequest{ReviewId: found["first"].GetId()}); err != nil || edited.GetReview().GetEditedValue() != long {
		t.Errorf("GetReview() = %v, %v, want the whole edited value", edited, err)
	}
	listed := found["long"]
	if listed.GetValue() != strings.Repeat("é", 1000) || !listed.GetValueTruncated() {
		t.Errorf("listed value of %d bytes, truncated %t, want 1000 characters", len(listed.GetValue()), listed.GetValueTruncated())
	}
	whole, err := srv.GetReview(mine, &enginev1.GetReviewRequest{ReviewId: listed.GetId()})
	if err != nil || whole.GetReview().GetValue() != long || whole.GetReview().GetValueTruncated() || whole.GetReview().GetNodeId() != "long" {
		t.Errorf("GetReview() = %v, %v, want the whole value", whole, err)
	}
	if others, err := srv.ListReviews(stranger, &enginev1.ListReviewsRequest{}); err != nil || len(others.GetReviews()) != 0 {
		t.Errorf("another user's ListReviews() = %v, %v", others, err)
	}

	listing := func(ctx context.Context, req *enginev1.ListReviewsRequest) error {
		_, err := srv.ListReviews(ctx, req)
		return err
	}
	getting := func(ctx context.Context, id string) error {
		_, err := srv.GetReview(ctx, &enginev1.GetReviewRequest{ReviewId: id})
		return err
	}
	assertError(t, listing(ctx, &enginev1.ListReviewsRequest{}), codes.Unauthenticated, "auth.unauthenticated")
	assertError(t, listing(mine, &enginev1.ListReviewsRequest{Limit: 101}), codes.InvalidArgument, "request.invalid")
	assertError(t, listing(mine, &enginev1.ListReviewsRequest{Cursor: "x"}), codes.InvalidArgument, "request.invalid")
	assertError(t, getting(ctx, listed.GetId()), codes.Unauthenticated, "auth.unauthenticated")
	assertError(t, getting(mine, "x"), codes.NotFound, "review.not_found")
	assertError(t, getting(stranger, listed.GetId()), codes.NotFound, "review.not_found")
	pool.Close()
	assertError(t, listing(mine, &enginev1.ListReviewsRequest{}), codes.Unavailable, "engine.unavailable")
	assertError(t, getting(mine, listed.GetId()), codes.Unavailable, "engine.unavailable")
}

func TestDecideReview(t *testing.T) {
	ctx := context.Background()
	pool := storetest.NewPool(t)
	q, err := riverq.New(pool, queue.Config{Concurrency: 1, DefaultMaxAttempts: 1}, nil)
	if err != nil {
		t.Fatal(err)
	}
	logger := slog.New(slog.DiscardHandler)
	srv := grpcapi.New(nil, nil, runs.New(pool, clock.System{}), step.NewReviews(pool, q, clock.System{}, logger), logger)
	user, approved, rejected, late := uuid.NewV7(), uuid.NewV7().String(), uuid.NewV7().String(), uuid.NewV7().String()
	// Each run has the identifier of its review.
	for id, wait := range map[string]string{approved: "1 hour", rejected: "1 hour", late: "-1 second"} {
		if _, err := pool.Exec(ctx, `
WITH h AS (INSERT INTO hooks (id, workflow_id, revision, user_id, workflow_version_id, trigger_node_id, provider_id, trigger_id, connection_id, enabled, poll_interval, next_poll_at)
           VALUES ($1::uuid, $1, 1, $2::uuid, $1, 'trigger', 'github', 'new_issue', $1, true, interval '1 minute', now())),
     e AS (INSERT INTO hook_events (id, hook_id, external_id, occurred_at) VALUES ($1, $1, 'e', now())),
     r AS (INSERT INTO runs (id, workflow_id, workflow_version_id, user_id, hook_event_id, status) VALUES ($1, $1, $1, $2, $1, 'suspended'))
SELECT 1`, id, user.String()); err != nil {
			t.Fatal(err)
		}
		for _, statement := range []string{
			`INSERT INTO run_steps (id, run_id, node_id) SELECT $1::uuid, $1, 'r' WHERE $2::uuid IS NOT NULL AND $3::text <> ''`,
			`INSERT INTO reviews (id, run_id, user_id, node_id, next_node_id, value, on_timeout, created_at, expires_at) VALUES ($1::uuid, $1, $2::uuid, 'r', 'n', 'Draft', 'expired', now(), now() + $3::text::interval)`,
		} {
			if _, err := pool.Exec(ctx, statement, id, user.String(), wait); err != nil {
				t.Fatalf("%s: %v", statement, err)
			}
		}
	}
	const approve, reject = enginev1.ReviewDecision_REVIEW_DECISION_APPROVE, enginev1.ReviewDecision_REVIEW_DECISION_REJECT
	mine, stranger := authtoken.WithUser(ctx, user.String()), authtoken.WithUser(ctx, uuid.NewV7().String())
	decide := func(ctx context.Context, id string, decision enginev1.ReviewDecision, value *string) (*enginev1.Review, error) {
		res, err := srv.DecideReview(ctx, &enginev1.DecideReviewRequest{ReviewId: id, Decision: decision, EditedValue: value})
		return res.GetReview(), err
	}
	refused := func(ctx context.Context, id string, decision enginev1.ReviewDecision, value *string) error {
		_, err := decide(ctx, id, decision, value)
		return err
	}

	for name, value := range map[string]string{"blank": " \n", "too long": strings.Repeat("é", 10001), "NUL": "a\x00b"} {
		t.Run(name, func(t *testing.T) {
			assertError(t, refused(mine, approved, approve, &value), codes.InvalidArgument, "request.validation_failed")
		})
	}
	assertError(t, refused(ctx, approved, approve, nil), codes.Unauthenticated, "auth.unauthenticated")
	assertError(t, refused(mine, "x", approve, nil), codes.NotFound, "review.not_found")
	assertError(t, refused(stranger, approved, approve, nil), codes.NotFound, "review.not_found")
	assertError(t, refused(mine, approved, 0, nil), codes.InvalidArgument, "request.invalid")
	assertError(t, refused(mine, late, approve, nil), codes.FailedPrecondition, "review.expired")

	longest := strings.Repeat("é", 10000)
	if r, err := decide(mine, approved, approve, &longest); err != nil || r.GetStatus() != enginev1.ReviewStatus_REVIEW_STATUS_APPROVED ||
		r.GetEditedValue() != longest || r.GetValue() != "Draft" || r.GetDecidedAt() == nil {
		t.Errorf("approve: %v, %v", r, err)
	}
	// A value makes no sense with a refusal, which keeps none.
	if r, err := decide(mine, rejected, reject, &longest); err != nil || r.GetStatus() != enginev1.ReviewStatus_REVIEW_STATUS_REJECTED || r.GetEditedValue() != "" {
		t.Errorf("reject: %v, %v", r, err)
	}
	assertError(t, refused(mine, approved, reject, nil), codes.FailedPrecondition, "review.already_decided")
	assertError(t, refused(mine, rejected, approve, nil), codes.FailedPrecondition, "review.already_decided")
	pool.Close()
	assertError(t, refused(mine, late, approve, nil), codes.Unavailable, "engine.unavailable")
}
