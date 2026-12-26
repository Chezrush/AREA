package scheduler_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Chezrush/AREA/server/internal/engine/scheduler"
	"github.com/Chezrush/AREA/server/internal/engine/store/storetest"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
	"github.com/Chezrush/AREA/server/internal/platform/queue"
	"github.com/Chezrush/AREA/server/internal/platform/queue/riverq"
)

var now = time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)

func newQueue(t *testing.T, pool *pgxpool.Pool) queue.Enqueuer {
	t.Helper()
	q, err := riverq.New(pool, queue.Config{Concurrency: 1, DefaultMaxAttempts: 3}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return q
}

func insertHook(ctx context.Context, t *testing.T, pool *pgxpool.Pool, enabled bool, nextPoll time.Time) uuid.UUID {
	t.Helper()
	id := uuid.NewV7()
	_, err := pool.Exec(ctx, `
INSERT INTO hooks (id, workflow_id, revision, user_id, workflow_version_id, trigger_node_id,
                   provider_id, trigger_id, connection_id, enabled, poll_interval, next_poll_at)
VALUES ($1, gen_random_uuid(), 1, gen_random_uuid(), gen_random_uuid(), 'trigger',
        'github', 'new_issue', gen_random_uuid(), $2, interval '1 minute', $3)`, id.String(), enabled, nextPoll)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func pollJobs(ctx context.Context, t *testing.T, pool *pgxpool.Pool) []string {
	t.Helper()
	rows, err := pool.Query(ctx, `SELECT args->>'hook_id' FROM river_job WHERE kind = 'engine.poll' AND queue = 'poll' ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return ids
}

func nextPoll(ctx context.Context, t *testing.T, pool *pgxpool.Pool, id uuid.UUID) time.Time {
	t.Helper()
	var at time.Time
	if err := pool.QueryRow(ctx, `SELECT next_poll_at FROM hooks WHERE id = $1`, id.String()).Scan(&at); err != nil {
		t.Fatal(err)
	}
	return at
}

func TestTick(t *testing.T) {
	ctx := context.Background()
	pool := storetest.NewPool(t)
	fake := clock.NewFake(now)
	s := scheduler.New(pool, newQueue(t, pool), fake, 100)

	due := insertHook(ctx, t, pool, true, now.Add(-time.Second))
	insertHook(ctx, t, pool, false, now.Add(-time.Second))
	insertHook(ctx, t, pool, true, now.Add(2*time.Minute))

	if n, err := s.Tick(ctx); err != nil || n != 1 {
		t.Fatalf("Tick() = %d, %v, want 1", n, err)
	}
	if jobs := pollJobs(ctx, t, pool); len(jobs) != 1 || jobs[0] != due.String() {
		t.Fatalf("poll jobs = %v, want [%s]", jobs, due)
	}
	if at := nextPoll(ctx, t, pool, due); !at.Equal(now.Add(time.Minute)) {
		t.Fatalf("next_poll_at = %v, want one interval later", at)
	}

	if n, err := s.Tick(ctx); err != nil || n != 0 {
		t.Fatalf("second Tick() = %d, %v, want 0", n, err)
	}

	// Due again while its first poll still waits: the unique key keeps one job.
	fake.Advance(time.Minute)
	if n, err := s.Tick(ctx); err != nil || n != 1 {
		t.Fatalf("Tick() one interval later = %d, %v, want 1", n, err)
	}
	if jobs := pollJobs(ctx, t, pool); len(jobs) != 1 {
		t.Fatalf("poll jobs = %v, want one", jobs)
	}
}

func TestTickClaimsAtMostOneBatch(t *testing.T) {
	ctx := context.Background()
	pool := storetest.NewPool(t)
	s := scheduler.New(pool, newQueue(t, pool), clock.NewFake(now), 2)
	for range 5 {
		insertHook(ctx, t, pool, true, now)
	}
	for _, want := range []int{2, 2, 1, 0} {
		if n, err := s.Tick(ctx); err != nil || n != want {
			t.Fatalf("Tick() = %d, %v, want %d", n, err, want)
		}
	}
}

func TestTwoSchedulersNeverClaimTheSameHook(t *testing.T) {
	ctx := context.Background()
	pool := storetest.NewPool(t)
	for range 10 {
		insertHook(ctx, t, pool, true, now)
	}
	q := newQueue(t, pool)

	var claimed atomic.Int64
	var wg sync.WaitGroup
	for range 2 {
		s := scheduler.New(pool, q, clock.NewFake(now), 3)
		wg.Go(func() {
			for {
				n, err := s.Tick(ctx)
				if err != nil {
					t.Error(err)
					return
				}
				if n == 0 {
					return
				}
				claimed.Add(int64(n))
			}
		})
	}
	wg.Wait()

	if got := claimed.Load(); got != 10 {
		t.Fatalf("claimed %d hooks in total, want 10", got)
	}
	if jobs := pollJobs(ctx, t, pool); len(jobs) != 10 {
		t.Fatalf("%d poll jobs, want 10", len(jobs))
	}
}

type failingQueue struct{}

func (failingQueue) EnqueueTx(context.Context, pgx.Tx, queue.JobArgs, queue.InsertOpts) error {
	return errors.New("queue down")
}

func TestTickChangesNothingWhenEnqueueFails(t *testing.T) {
	ctx := context.Background()
	pool := storetest.NewPool(t)
	id := insertHook(ctx, t, pool, true, now)

	if _, err := scheduler.New(pool, failingQueue{}, clock.NewFake(now), 100).Tick(ctx); err == nil {
		t.Fatal("Tick() = nil, want the enqueue error")
	}
	if at := nextPoll(ctx, t, pool, id); !at.Equal(now) {
		t.Fatalf("next_poll_at = %v, want it unchanged", at)
	}
}

func TestRunTicksUntilCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	pool := storetest.NewPool(t)
	for range 3 {
		insertHook(ctx, t, pool, true, now)
	}
	s := scheduler.New(pool, newQueue(t, pool), clock.NewFake(now), 2)

	done := make(chan error, 1)
	go func() { done <- s.Run(ctx, 10*time.Millisecond, slog.New(slog.DiscardHandler)) }()
	deadline := time.Now().Add(5 * time.Second)
	for len(pollJobs(ctx, t, pool)) < 3 {
		if time.Now().After(deadline) {
			t.Fatalf("poll jobs = %v, want 3", pollJobs(ctx, t, pool))
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatalf("Run() = %v", err)
	}
}

func TestRunLogsFailedTicksAndGoesOn(t *testing.T) {
	pool := storetest.NewPool(t)
	q := newQueue(t, pool)
	pool.Close()
	var logs bytes.Buffer
	s := scheduler.New(pool, q, clock.NewFake(now), 100)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if err := s.Run(ctx, 10*time.Millisecond, slog.New(slog.NewTextHandler(&logs, nil))); err != nil {
		t.Fatalf("Run() = %v", err)
	}
	if n := strings.Count(logs.String(), "scheduler tick failed"); n < 2 {
		t.Fatalf("%d failed ticks logged, want the loop to go on: %s", n, logs.String())
	}
}
