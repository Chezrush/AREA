package step_test

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/google/go-cmp/cmp"

	"github.com/Chezrush/AREA/server/internal/engine/step"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
	"github.com/Chezrush/AREA/server/internal/platform/queue"
)

const decidedAt = "2026-12-14T09:00:30Z"

// reviewsAt answers reviews some time after the runs of the environment started.
func (e *env) reviewsAt(after time.Duration, q queue.Enqueuer) *step.Reviews {
	return step.NewReviews(e.pool, q, clock.NewFake(now.Add(after)), slog.New(slog.NewTextHandler(e.logs, nil)))
}

// waiting starts a run and stops it at its review, one minute before the deadline.
func (e *env) waiting(ctx context.Context, t *testing.T) (run, review uuid.UUID) {
	t.Helper()
	run = e.start(ctx, t, map[string]any{"title": "Draft"}, reviewNode, reaction("4", "send_message", map[string]any{"text": "{{ node_r.value }} ({{ node_r.decided_by }})"}))
	e.drain(ctx, t)
	var id string
	if err := e.pool.QueryRow(ctx, `SELECT id::text FROM reviews WHERE run_id = $1`, run.String()).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return run, uuid.MustParse(id)
}

var reviewNode = review("r", "{{ trigger.title }}")

func TestAnApprovalRunsTheNextStep(t *testing.T) {
	// Not a reference any more: what the user types is a text.
	edited := "Edited {{ trigger.title }}"
	for name, tt := range map[string]struct {
		edited *string
		want   string
	}{
		"as it is": {nil, "Draft"},
		"edited":   {&edited, edited},
	} {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			e := newEnv(t)
			run, id := e.waiting(ctx, t)
			reviews := e.reviewsAt(30*time.Second, e.queue)
			answer := step.Answer{UserID: e.user, ReviewID: id, Approve: true, EditedValue: tt.edited}
			if err := reviews.Decide(ctx, answer); err != nil {
				t.Fatal(err)
			}
			s := e.state(ctx, t, run)
			if s.status != "running" || s.finished || e.waitingJobs(ctx, t) != 1 {
				t.Errorf("run = %+v with %d jobs, want it running with one", s, e.waitingJobs(ctx, t))
			}
			want := map[string]any{"value": tt.want, "decision": "approved", "decided_by": "user", "decided_at": decidedAt}
			if diff := cmp.Diff(want, s.steps["r"].outputs); diff != "" || s.steps["r"].status != "succeeded" || s.steps["r"].inputs["value"] != "Draft" {
				t.Errorf("review step = %+v (-want +got):\n%s", s.steps["r"], diff)
			}

			// The same answer again, with another value, changes nothing.
			other := "Another"
			if err := reviews.Decide(ctx, step.Answer{UserID: e.user, ReviewID: id, Approve: true, EditedValue: &other}); err != nil {
				t.Errorf("approve again: %v", err)
			}
			e.drain(ctx, t)
			if err := reviews.Decide(ctx, answer); err != nil {
				t.Errorf("approve once the run is finished: %v", err)
			}
			if err := reviews.Decide(ctx, step.Answer{UserID: e.user, ReviewID: id}); !errors.Is(err, step.ErrReviewDecided) {
				t.Errorf("reject after the approval: %v", err)
			}
			effects := e.connector.Effects()
			if len(effects) != 1 || effects[0].Params["text"] != tt.want+" (user)" {
				t.Errorf("effects = %+v, want one with %q", effects, tt.want)
			}
			if s := e.state(ctx, t, run); s.status != "succeeded" || s.steps["4"].status != "succeeded" {
				t.Errorf("run = %+v, want succeeded", s)
			}
			var stored *string
			if err := e.pool.QueryRow(ctx, `SELECT edited_value FROM reviews WHERE id = $1 AND status = 'approved' AND value = 'Draft'`, id.String()).Scan(&stored); err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.edited, stored); diff != "" {
				t.Errorf("edited value (-want +got):\n%s", diff)
			}
			if logs := e.logs.String(); strings.Count(logs, "review decided") != 1 || strings.Contains(logs, "Draft") || strings.Contains(logs, "Edited") {
				t.Errorf("want one decision logged, without its value:\n%s", logs)
			}
		})
	}
}

func TestARefusalEndsTheRun(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	run, id := e.waiting(ctx, t)
	reviews := e.reviewsAt(30*time.Second, e.queue)
	for range 2 {
		if err := reviews.Decide(ctx, step.Answer{UserID: e.user, ReviewID: id}); err != nil {
			t.Fatal(err)
		}
	}
	if err := reviews.Decide(ctx, step.Answer{UserID: e.user, ReviewID: id, Approve: true}); !errors.Is(err, step.ErrReviewDecided) {
		t.Errorf("approve after the refusal: %v", err)
	}
	s := e.state(ctx, t, run)
	if _, reached := s.steps["4"]; reached || s.status != "rejected" || !s.finished || s.code != "" {
		t.Errorf("run = %+v, want rejected before the next step", s)
	}
	want := map[string]any{"decision": "rejected", "decided_by": "user", "decided_at": decidedAt}
	if diff := cmp.Diff(want, s.steps["r"].outputs); diff != "" || s.steps["r"].status != "succeeded" {
		t.Errorf("review step = %+v (-want +got):\n%s", s.steps["r"], diff)
	}
	var letters int
	if err := e.pool.QueryRow(ctx, `SELECT count(*) FROM dead_letters`).Scan(&letters); err != nil || letters != 0 {
		t.Errorf("%d dead letters, %v, want none", letters, err)
	}
	if e.waitingJobs(ctx, t) != 0 || len(e.connector.Effects()) != 0 {
		t.Errorf("%d jobs and %d effects, want none", e.waitingJobs(ctx, t), len(e.connector.Effects()))
	}
	if n := strings.Count(e.logs.String(), `msg="run finished"`); n != 1 || !strings.Contains(e.logs.String(), "status=rejected") {
		t.Errorf("the end is logged %d times, want once as rejected:\n%s", n, e.logs)
	}
}

func TestAnAnswerThatCannotBeTaken(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	run, id := e.waiting(ctx, t)
	before := e.rows(ctx, t, run)
	early, late := e.reviewsAt(time.Minute-time.Microsecond, e.queue), e.reviewsAt(time.Minute, e.queue)
	for _, approve := range []bool{true, false} {
		if err := late.Decide(ctx, step.Answer{UserID: e.user, ReviewID: id, Approve: approve}); !errors.Is(err, step.ErrReviewExpired) {
			t.Errorf("approve=%t at the deadline: %v", approve, err)
		}
		if err := early.Decide(ctx, step.Answer{UserID: uuid.NewV7(), ReviewID: id, Approve: approve}); !errors.Is(err, step.ErrReviewNotFound) {
			t.Errorf("approve=%t by another user: %v", approve, err)
		}
		if err := early.Decide(ctx, step.Answer{UserID: e.user, ReviewID: uuid.NewV7(), Approve: approve}); !errors.Is(err, step.ErrReviewNotFound) {
			t.Errorf("approve=%t an unknown review: %v", approve, err)
		}
	}
	// Nothing is kept of an approval whose next step cannot be queued.
	if err := e.reviewsAt(0, brokenQueue{}).Decide(ctx, step.Answer{UserID: e.user, ReviewID: id, Approve: true}); err == nil {
		t.Error("no error without a queue")
	}
	if got := e.reviews(ctx, t, run); got[0].status != "pending" || e.rows(ctx, t, run) != before {
		t.Errorf("review = %+v, run = %s, want both unchanged", got[0], e.rows(ctx, t, run))
	}
	if err := early.Decide(ctx, step.Answer{UserID: e.user, ReviewID: id, Approve: true}); err != nil {
		t.Errorf("just before the deadline: %v", err)
	}

	_, second := e.waiting(ctx, t)
	if _, err := e.pool.Exec(ctx, `UPDATE reviews SET status = 'expired', decided_at = now() WHERE id = $1`, second.String()); err != nil {
		t.Fatal(err)
	}
	if err := early.Decide(ctx, step.Answer{UserID: e.user, ReviewID: second}); !errors.Is(err, step.ErrReviewExpired) {
		t.Errorf("a review already expired: %v", err)
	}
}

func TestOnlyOneOfTwoAnswersWins(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	reviews := step.NewReviews(e.pool, e.queue, clock.NewFake(now), slog.New(slog.DiscardHandler))
	for range 5 {
		run, id := e.waiting(ctx, t)
		errs := make([]error, 2)
		var wg sync.WaitGroup
		for i := range errs {
			wg.Go(func() { errs[i] = reviews.Decide(ctx, step.Answer{UserID: e.user, ReviewID: id, Approve: i == 0}) })
		}
		wg.Wait()
		status := e.state(ctx, t, run).status
		approved := errs[0] == nil && errors.Is(errs[1], step.ErrReviewDecided) && status == "running"
		rejected := errs[1] == nil && errors.Is(errs[0], step.ErrReviewDecided) && status == "rejected"
		if approved == rejected {
			t.Errorf("approve: %v, reject: %v, run %s", errs[0], errs[1], status)
		}
		e.drain(ctx, t)
	}
}

// The user is not asked twice for the same run.
func TestAReplayKeepsTheApproval(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	repair := e.failing()
	run := e.start(ctx, t, map[string]any{"title": "Draft"}, reviewNode, reaction("b", "pin_message", map[string]any{"text": "{{ node_r.value }}"}))
	e.drain(ctx, t)
	var id string
	if err := e.pool.QueryRow(ctx, `SELECT id::text FROM reviews`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	edited := "Edited"
	if err := e.reviewsAt(0, e.queue).Decide(ctx, step.Answer{UserID: e.user, ReviewID: uuid.MustParse(id), Approve: true, EditedValue: &edited}); err != nil {
		t.Fatal(err)
	}
	e.drain(ctx, t)
	repair()
	replay := e.replay(ctx, t, run, "")
	e.drain(ctx, t)
	if s := e.state(ctx, t, replay); s.status != "succeeded" || s.steps["b"].inputs["text"] != "Edited" {
		t.Errorf("replay = %+v, want succeeded with the approved value", s)
	}
}

// A review opened before its next step was stored: the run fails, it does not stay suspended.
func TestAnApprovalWithoutANextStepFailsTheRun(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	run, id := e.waiting(ctx, t)
	if _, err := e.pool.Exec(ctx, `UPDATE reviews SET next_node_id = ''`); err != nil {
		t.Fatal(err)
	}
	if err := e.reviewsAt(0, e.queue).Decide(ctx, step.Answer{UserID: e.user, ReviewID: id, Approve: true}); err != nil {
		t.Fatal(err)
	}
	e.drain(ctx, t)
	if s := e.state(ctx, t, run); s.status != "failed" || s.code != step.CodeNodeNotFound {
		t.Errorf("run = %+v, want failed with %s", s, step.CodeNodeNotFound)
	}
}
