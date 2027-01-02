package step_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/google/go-cmp/cmp"

	"github.com/Chezrush/AREA/server/internal/engine/remote"
	"github.com/Chezrush/AREA/server/internal/engine/step"
)

// waitingFor stops a run at a review of one minute that ends as onTimeout without an answer.
func (e *env) waitingFor(ctx context.Context, t *testing.T, onTimeout remote.Timeout) (run, review uuid.UUID) {
	t.Helper()
	node := remote.Node{ID: "r", Kind: remote.Review, Review: &remote.ReviewSettings{Value: "{{ trigger.title }}", Delay: time.Minute, OnTimeout: onTimeout}}
	run = e.start(ctx, t, map[string]any{"title": "Draft"}, node, reaction("4", "send_message", map[string]any{"text": "{{ node_r.value }} ({{ node_r.decided_by }})"}))
	e.drain(ctx, t)
	var id string
	if err := e.pool.QueryRow(ctx, `SELECT id::text FROM reviews WHERE run_id = $1`, run.String()).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return run, uuid.MustParse(id)
}

func TestAReviewWithoutAnAnswerEndsAsItsNodeSays(t *testing.T) {
	for onTimeout, want := range map[remote.Timeout]struct {
		run     string
		effects int
	}{
		remote.Expired:  {"expired", 0},
		remote.Rejected: {"rejected", 0},
		remote.Approved: {"succeeded", 1},
	} {
		t.Run(string(onTimeout), func(t *testing.T) {
			ctx := context.Background()
			e := newEnv(t)
			run, _ := e.waitingFor(ctx, t, onTimeout)
			if n, err := e.reviewsAt(time.Minute-time.Microsecond, e.queue).Expire(ctx, 10); err != nil || n != 0 {
				t.Errorf("just before the deadline: %d due, %v, want none", n, err)
			}
			if s := e.state(ctx, t, run); s.status != "suspended" {
				t.Fatalf("run = %+v, want suspended until the deadline", s)
			}
			for _, due := range []int{1, 0} {
				if n, err := e.reviewsAt(time.Minute, e.queue).Expire(ctx, 10); err != nil || n != due {
					t.Errorf("at the deadline: %d due, %v, want %d", n, err, due)
				}
			}
			e.drain(ctx, t)

			s := e.state(ctx, t, run)
			if s.status != want.run || !s.finished || s.code != "" {
				t.Errorf("run = %+v, want %s without an error", s, want.run)
			}
			outputs := map[string]any{"decision": string(onTimeout), "decided_by": "timeout", "decided_at": "2026-12-14T09:01:00Z"}
			if onTimeout == remote.Approved {
				outputs["value"] = "Draft"
			}
			if diff := cmp.Diff(outputs, s.steps["r"].outputs); diff != "" || s.steps["r"].status != "succeeded" {
				t.Errorf("review step = %+v (-want +got):\n%s", s.steps["r"], diff)
			}
			effects := e.connector.Effects()
			if len(effects) != want.effects || (len(effects) == 1 && effects[0].Params["text"] != "Draft (timeout)") {
				t.Errorf("effects = %+v, want %d", effects, want.effects)
			}
			var letters, timedOut int
			if err := e.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM dead_letters), (SELECT count(*) FROM reviews WHERE timed_out AND status = $1)`, string(onTimeout)).Scan(&letters, &timedOut); err != nil || letters != 0 || timedOut != 1 {
				t.Errorf("%d dead letters and %d reviews timed out, %v, want none and one", letters, timedOut, err)
			}
			if logs := e.logs.String(); strings.Count(logs, "by=timeout") != 1 || strings.Count(logs, `msg="run finished"`) != 1 {
				t.Errorf("want the decision and the end logged once:\n%s", logs)
			}
		})
	}
}

func TestAnAnswerBeforeTheDeadlineStands(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	run, id := e.waitingFor(ctx, t, remote.Rejected)
	if err := e.reviewsAt(time.Second, e.queue).Decide(ctx, step.Answer{UserID: e.user, ReviewID: id, Approve: true}); err != nil {
		t.Fatal(err)
	}
	if n, err := e.reviewsAt(time.Hour, e.queue).Expire(ctx, 10); err != nil || n != 0 {
		t.Errorf("%d due, %v, want none", n, err)
	}
	e.drain(ctx, t)
	if s := e.state(ctx, t, run); s.status != "succeeded" || s.steps["r"].outputs["decided_by"] != "user" {
		t.Errorf("run = %+v, want the answer kept", s)
	}
}

// The user answers at the last moment, while two schedulers apply the deadline.
func TestTheAnswerOrTheDeadlineWins(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	user, late := e.reviewsAt(time.Minute-time.Microsecond, e.queue), e.reviewsAt(time.Minute, e.queue)
	for range 5 {
		run, id := e.waitingFor(ctx, t, remote.Expired)
		e.logs.Reset()
		var answered error
		var wg sync.WaitGroup
		wg.Go(func() { answered = user.Decide(ctx, step.Answer{UserID: e.user, ReviewID: id, Approve: true}) })
		for range 2 {
			wg.Go(func() {
				if _, err := late.Expire(ctx, 10); err != nil {
					t.Error(err)
				}
			})
		}
		wg.Wait()
		status := e.state(ctx, t, run).status
		approved := answered == nil && status == "running"
		expired := errors.Is(answered, step.ErrReviewExpired) && status == "expired"
		if approved == expired {
			t.Errorf("answer: %v, run %s", answered, status)
		}
		if n := strings.Count(e.logs.String(), "review decided"); n != 1 {
			t.Errorf("%d decisions, want one", n)
		}
		e.drain(ctx, t)
	}
}

func TestAReviewThatCannotEndDoesNotHoldTheOthers(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	stuck, _ := e.waitingFor(ctx, t, remote.Approved) // needs the queue
	free, _ := e.waitingFor(ctx, t, remote.Expired)
	if n, err := e.reviewsAt(time.Hour, brokenQueue{}).Expire(ctx, 10); err == nil || n != 2 {
		t.Errorf("%d due, %v, want both and an error", n, err)
	}
	if a, b := e.state(ctx, t, stuck).status, e.state(ctx, t, free).status; a != "suspended" || b != "expired" {
		t.Errorf("runs %s and %s, want suspended and expired", a, b)
	}
	// Tried again at the next tick, one batch at a time.
	if n, err := e.reviewsAt(time.Hour, e.queue).Expire(ctx, 1); err != nil || n != 1 {
		t.Errorf("%d due, %v, want the one left", n, err)
	}
	if s := e.state(ctx, t, stuck); s.status != "running" {
		t.Errorf("run = %+v, want running", s)
	}
}

func TestExpireTakesTheOldestDeadlinesFirst(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	_, later := e.waitingFor(ctx, t, remote.Expired)
	_, first := e.waitingFor(ctx, t, remote.Expired)
	if _, err := e.pool.Exec(ctx, `UPDATE reviews SET expires_at = expires_at - interval '1 second' WHERE id = $1`, first.String()); err != nil {
		t.Fatal(err)
	}
	if n, err := e.reviewsAt(time.Hour, e.queue).Expire(ctx, 1); err != nil || n != 1 {
		t.Fatalf("%d due, %v, want one", n, err)
	}
	var waits string
	if err := e.pool.QueryRow(ctx, `SELECT id::text FROM reviews WHERE status = 'pending'`).Scan(&waits); err != nil || waits != later.String() {
		t.Errorf("%s still waits, %v, want %s", waits, err, later)
	}
}
