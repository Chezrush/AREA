package runs_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Chezrush/AREA/server/internal/engine/runs"
	"github.com/Chezrush/AREA/server/internal/engine/store/storetest"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
)

var base = time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)

type fixture struct {
	pool *pgxpool.Pool
	hook uuid.UUID
	n    int
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	pool := storetest.NewPool(t)
	hook := uuid.NewV7()
	_, err := pool.Exec(context.Background(), `
INSERT INTO hooks (id, workflow_id, revision, user_id, workflow_version_id, trigger_node_id,
                   provider_id, trigger_id, connection_id, enabled, poll_interval, next_poll_at)
VALUES ($1, gen_random_uuid(), 1, gen_random_uuid(), gen_random_uuid(), 'trigger',
        'github', 'new_issue', gen_random_uuid(), true, interval '1 minute', now())`, hook.String())
	if err != nil {
		t.Fatal(err)
	}
	return &fixture{pool: pool, hook: hook}
}

// addRun stores a run created at createdAt, with its own event.
func (f *fixture) addRun(ctx context.Context, t *testing.T, user, workflow uuid.UUID, createdAt time.Time) uuid.UUID {
	t.Helper()
	f.n++
	event, run := uuid.NewV7(), uuid.NewV7()
	_, err := f.pool.Exec(ctx, `
INSERT INTO hook_events (id, hook_id, external_id, occurred_at, outputs) VALUES ($1, $2, $3, now(), '{}')`,
		event.String(), f.hook.String(), fmt.Sprintf("e%d", f.n))
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.pool.Exec(ctx, `
INSERT INTO runs (id, workflow_id, workflow_version_id, user_id, hook_event_id, trigger_outputs, created_at)
VALUES ($1, $2, gen_random_uuid(), $3, $4, '{"title": "Bug"}', $5)`,
		run.String(), workflow.String(), user.String(), event.String(), createdAt)
	if err != nil {
		t.Fatal(err)
	}
	return run
}

func TestListPaginatesNewestFirst(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	user, workflow := uuid.NewV7(), uuid.NewV7()
	for i := range 25 {
		// Pairs share a created_at: the id breaks the tie.
		f.addRun(ctx, t, user, workflow, base.Add(time.Duration(i/2)*time.Second))
	}
	f.addRun(ctx, t, uuid.NewV7(), workflow, base)

	store := runs.New(f.pool, clock.System{})
	var seen []runs.Run
	cursor := ""
	for _, want := range []int{10, 10, 5} {
		page, next, err := store.List(ctx, user, runs.Filter{Limit: 10, Cursor: cursor})
		if err != nil {
			t.Fatal(err)
		}
		if len(page) != want {
			t.Fatalf("page of %d runs, want %d", len(page), want)
		}
		seen = append(seen, page...)
		cursor = next
	}
	if cursor != "" {
		t.Fatalf("last page has a next cursor %q", cursor)
	}

	ids := map[uuid.UUID]bool{}
	for i, r := range seen {
		if ids[r.ID] {
			t.Fatalf("run %s listed twice", r.ID)
		}
		ids[r.ID] = true
		if i > 0 {
			prev := seen[i-1]
			if r.CreatedAt.After(prev.CreatedAt) || (r.CreatedAt.Equal(prev.CreatedAt) && r.ID.String() > prev.ID.String()) {
				t.Fatalf("run %d is not older than run %d", i, i-1)
			}
		}
	}
	if seen[0].TriggerOutputs["title"] != "Bug" || seen[0].Steps != nil || seen[0].StartedAt != nil {
		t.Fatalf("first run = %+v", seen[0])
	}
}

func TestListFiltersByWorkflow(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	user, mine := uuid.NewV7(), uuid.NewV7()
	want := f.addRun(ctx, t, user, mine, base)
	f.addRun(ctx, t, user, uuid.NewV7(), base)

	page, next, err := runs.New(f.pool, clock.System{}).List(ctx, user, runs.Filter{WorkflowID: mine, Limit: 10})
	if err != nil || len(page) != 1 || page[0].ID != want || next != "" {
		t.Fatalf("List() = %+v, %q, %v", page, next, err)
	}
}

func TestListRefusesForeignCursors(t *testing.T) {
	store := runs.New(newFixture(t).pool, clock.System{})
	for _, c := range []string{"not base64!", "bm90IGpzb24", "e30"} {
		if _, _, err := store.List(context.Background(), uuid.NewV7(), runs.Filter{Limit: 10, Cursor: c}); !errors.Is(err, runs.ErrInvalidCursor) {
			t.Errorf("cursor %q: %v, want ErrInvalidCursor", c, err)
		}
	}
}

func TestGet(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	user := uuid.NewV7()
	id := f.addRun(ctx, t, user, uuid.NewV7(), base)
	_, err := f.pool.Exec(ctx, `
INSERT INTO run_steps (id, run_id, node_id, status, attempt, inputs, outputs, error_code, created_at, started_at, finished_at)
VALUES (gen_random_uuid(), $1, 'trigger', 'succeeded', 1, '{}', '{"title": "Bug"}', NULL, $2, $2, $2),
       (gen_random_uuid(), $1, '2', 'failed', 3, '{"text": "Bug"}', '{}', 'provider.rejected', $3, $3, NULL)`,
		id.String(), base, base.Add(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	store := runs.New(f.pool, clock.System{})

	r, err := store.Get(ctx, user, id)
	if err != nil {
		t.Fatal(err)
	}
	if r.FailedNodeID != "2" || r.LastNodeID != "2" {
		t.Fatalf("run = %+v", r)
	}
	if len(r.Steps) != 2 || r.Steps[0].NodeID != "trigger" || r.Steps[1].NodeID != "2" {
		t.Fatalf("steps = %+v", r.Steps)
	}
	s := r.Steps[1]
	if s.Status != "failed" || s.Attempt != 3 || s.Inputs["text"] != "Bug" || s.ErrorCode != "provider.rejected" ||
		s.StartedAt == nil || s.FinishedAt != nil {
		t.Fatalf("step 2 = %+v", s)
	}

	for name, call := range map[string]func() error{
		"another user's run": func() error { _, err := store.Get(ctx, uuid.NewV7(), id); return err },
		"unknown run":        func() error { _, err := store.Get(ctx, user, uuid.NewV7()); return err },
	} {
		if err := call(); !errors.Is(err, runs.ErrNotFound) {
			t.Errorf("%s: %v, want ErrNotFound", name, err)
		}
	}
}

// A worker of an earlier version leaves next_retry_at when the run goes on.
func TestNextRetryIsThatOfARetryingRun(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	store, user := runs.New(f.pool, clock.System{}), uuid.NewV7()
	run := f.addRun(ctx, t, user, uuid.NewV7(), base)
	for _, status := range []string{"retrying", "running", "failed"} {
		if _, err := f.pool.Exec(ctx, `UPDATE runs SET status = $2, next_retry_at = now() WHERE id = $1`, run.String(), status); err != nil {
			t.Fatal(err)
		}
		one, err := store.Get(ctx, user, run)
		if err != nil {
			t.Fatal(err)
		}
		list, _, err := store.List(ctx, user, runs.Filter{Limit: 1})
		if err != nil {
			t.Fatal(err)
		}
		if want := status == "retrying"; (one.NextRetryAt != nil) != want || (list[0].NextRetryAt != nil) != want {
			t.Errorf("%s: next retry at %v, %v in the list", status, one.NextRetryAt, list[0].NextRetryAt)
		}
	}
}
