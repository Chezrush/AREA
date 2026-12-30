package runs_test

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/google/go-cmp/cmp"

	"github.com/Chezrush/AREA/server/internal/engine/runs"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
)

// addDeadLetter stores a run of the user that failed at node 2.
func (f *fixture) addDeadLetter(ctx context.Context, t *testing.T, user, workflow uuid.UUID, at time.Time) (letter, run uuid.UUID) {
	t.Helper()
	letter, run = uuid.NewV7(), f.addRun(ctx, t, user, workflow, at)
	_, err := f.pool.Exec(ctx, `
INSERT INTO run_steps (id, run_id, node_id, status, attempt, inputs, error_code, provider_status, retry_after_seconds)
VALUES (gen_random_uuid(), $1, '2', 'failed', 3, '{"text": "Bug"}', 'provider.unavailable', 503, 30)`, run.String())
	if err == nil {
		_, err = f.pool.Exec(ctx, `
INSERT INTO dead_letters (id, run_id, user_id, node_id, created_at) VALUES ($1, $2, $3, '2', $4)`, letter.String(), run.String(), user.String(), at)
	}
	if err != nil {
		t.Fatal(err)
	}
	f.finish(ctx, t, run, "failed", "provider.unavailable")
	return letter, run
}

func TestDeadLettersAreListedNewestFirst(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	user, workflow := uuid.NewV7(), uuid.NewV7()
	var want []uuid.UUID
	// The last two share their time: the identifier orders them.
	for _, hour := range []int{0, 1, 2, 2} {
		id, _ := f.addDeadLetter(ctx, t, user, workflow, base.Add(time.Duration(hour)*time.Hour))
		want = append([]uuid.UUID{id}, want...)
	}
	f.addDeadLetter(ctx, t, uuid.NewV7(), workflow, base)
	f.addRun(ctx, t, user, workflow, base)
	store := runs.New(f.pool, clock.System{})

	var got []uuid.UUID
	for cursor, pages := "", 0; pages == 0 || cursor != ""; pages++ {
		page, next, err := store.DeadLetters(ctx, user, 3, cursor, nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, letter := range page {
			got = append(got, letter.ID)
			if letter.Inputs != nil {
				t.Errorf("the list carries inputs: %+v", letter)
			}
		}
		cursor = next
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("dead letters (-want +got):\n%s", diff)
	}
	if _, _, err := store.DeadLetters(ctx, user, 3, "x", nil); !errors.Is(err, runs.ErrInvalidCursor) {
		t.Errorf("foreign cursor: %v", err)
	}
}

func TestDeadLetterTellsWhatFailed(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	user, workflow := uuid.NewV7(), uuid.NewV7()
	id, run := f.addDeadLetter(ctx, t, user, workflow, base)
	store := runs.New(f.pool, clock.System{})

	got, err := store.DeadLetter(ctx, user, id)
	if err != nil {
		t.Fatal(err)
	}
	want := runs.DeadLetter{
		ID: id, RunID: run, WorkflowID: workflow, WorkflowVersionID: got.WorkflowVersionID, NodeID: "2", Attempts: 3,
		ErrorCode: "provider.unavailable", Failure: &runs.Failure{Status: 503, RetryAfter: 30 * time.Second},
		CreatedAt: got.CreatedAt, Inputs: map[string]any{"text": "Bug"},
	}
	if diff := cmp.Diff(want, got); diff != "" || !got.CreatedAt.Equal(base) {
		t.Errorf("dead letter created at %v (-want +got):\n%s", got.CreatedAt, diff)
	}
	for name, call := range map[string]func() error{
		"another user's": func() error { _, err := store.DeadLetter(ctx, uuid.NewV7(), id); return err },
		"id of its run":  func() error { _, err := store.DeadLetter(ctx, user, run); return err },
		"never created":  func() error { _, err := store.DeadLetter(ctx, user, uuid.NewV7()); return err },
	} {
		if err := call(); !errors.Is(err, runs.ErrNoDeadLetter) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
