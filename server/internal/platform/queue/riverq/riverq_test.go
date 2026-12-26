package riverq

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"

	"github.com/Chezrush/AREA/server/internal/platform/pgtest"
	"github.com/Chezrush/AREA/server/internal/platform/queue"
)

type testArgs struct {
	N int `json:"n"`
}

func (testArgs) Kind() string { return "test" }

type workerFunc func(context.Context, *queue.Job[testArgs]) error

func (f workerFunc) Work(ctx context.Context, job *queue.Job[testArgs]) error { return f(ctx, job) }

var cfg = queue.Config{Concurrency: 2, DefaultMaxAttempts: 3}

func newPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool := pgtest.NewPool(t)
	m, err := rivermigrate.New(riverpgxv5.New(pool), nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.Migrate(context.Background(), rivermigrate.DirectionUp, nil); err != nil {
		t.Fatal(err)
	}
	return pool
}

func newQueue(t *testing.T, pool *pgxpool.Pool, w workerFunc) *Queue {
	t.Helper()
	var ws *Workers
	if w != nil {
		ws = NewWorkers()
		AddWorker[testArgs](ws, w)
	}
	q, err := New(pool, cfg, ws)
	if err != nil {
		t.Fatal(err)
	}
	return q
}

func enqueue(t *testing.T, pool *pgxpool.Pool, q *Queue, args testArgs, opts queue.InsertOpts, commit bool) {
	t.Helper()
	ctx := context.Background()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := q.EnqueueTx(ctx, tx, args, opts); err != nil {
		t.Fatal(err)
	}
	if commit {
		err = tx.Commit(ctx)
	} else {
		err = tx.Rollback(ctx)
	}
	if err != nil {
		t.Fatal(err)
	}
}

func countJobs(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), "SELECT count(*) FROM river_job").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

type jobRow struct {
	state   string
	attempt int
}

func onlyJob(t *testing.T, pool *pgxpool.Pool) jobRow {
	t.Helper()
	var j jobRow
	if err := pool.QueryRow(context.Background(), "SELECT state, attempt FROM river_job").Scan(&j.state, &j.attempt); err != nil {
		t.Fatal(err)
	}
	return j
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// run starts q.Run and returns a function that stops it and returns its error.
func run(t *testing.T, q *Queue, shutdownTimeout time.Duration) func() error {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- q.Run(ctx, shutdownTimeout) }()
	stopped := false
	stop := func() error {
		if stopped {
			return nil
		}
		stopped = true
		cancel()
		select {
		case err := <-done:
			return err
		case <-time.After(30 * time.Second):
			t.Fatal("Run did not return after ctx was done")
			return nil
		}
	}
	t.Cleanup(func() { _ = stop() })
	return stop
}

func TestInsertOpts(t *testing.T) {
	at := time.Date(2026, 12, 14, 23, 42, 0, 0, time.UTC)
	got := insertOpts(queue.InsertOpts{Unique: true, ScheduledAt: at, MaxAttempts: 5, Queue: "poll"})
	if got == nil {
		t.Fatal("insertOpts() = nil")
	}
	if !got.UniqueOpts.ByArgs || len(got.UniqueOpts.ByState) != len(uniqueStates) {
		t.Fatalf("UniqueOpts = %+v, want ByArgs and uniqueStates", got.UniqueOpts)
	}
	if !got.ScheduledAt.Equal(at) || got.MaxAttempts != 5 || got.Queue != "poll" {
		t.Fatalf("insertOpts() = %+v", got)
	}
	zero := insertOpts(queue.InsertOpts{})
	if zero == nil || zero.UniqueOpts.ByArgs || zero.UniqueOpts.ByState != nil || !zero.ScheduledAt.IsZero() || zero.MaxAttempts != 0 || zero.Queue != "" {
		t.Fatalf("insertOpts(zero) = %+v, want no uniqueness, no delay, default attempts", zero)
	}
}

func TestRollbackDropsTheJob(t *testing.T) {
	pool := newPool(t)
	q := newQueue(t, pool, nil)
	enqueue(t, pool, q, testArgs{N: 1}, queue.InsertOpts{}, false)
	if n := countJobs(t, pool); n != 0 {
		t.Fatalf("after rollback: %d jobs, want 0", n)
	}
	enqueue(t, pool, q, testArgs{N: 1}, queue.InsertOpts{}, true)
	if n := countJobs(t, pool); n != 1 {
		t.Fatalf("after commit: %d jobs, want 1", n)
	}
}

func TestUniqueJobIsInsertedOnce(t *testing.T) {
	pool := newPool(t)
	q := newQueue(t, pool, nil)
	unique := queue.InsertOpts{Unique: true}
	enqueue(t, pool, q, testArgs{N: 1}, unique, true)
	enqueue(t, pool, q, testArgs{N: 1}, unique, true)
	if n := countJobs(t, pool); n != 1 {
		t.Fatalf("same unique job twice: %d jobs, want 1", n)
	}
	enqueue(t, pool, q, testArgs{N: 2}, unique, true)
	enqueue(t, pool, q, testArgs{N: 3}, queue.InsertOpts{}, true)
	enqueue(t, pool, q, testArgs{N: 3}, queue.InsertOpts{}, true)
	if n := countJobs(t, pool); n != 4 {
		t.Fatalf("other args and non-unique jobs: %d jobs, want 4", n)
	}
}

func TestDelayedJobIsScheduled(t *testing.T) {
	pool := newPool(t)
	q := newQueue(t, pool, nil)
	enqueue(t, pool, q, testArgs{N: 1}, queue.InsertOpts{ScheduledAt: time.Now().Add(time.Hour)}, true)
	if j := onlyJob(t, pool); j.state != "scheduled" {
		t.Fatalf("state = %s, want scheduled", j.state)
	}
}

func TestRunWorksJobsAndUniqueAllowsAgainAfterCompletion(t *testing.T) {
	pool := newPool(t)
	worked := make(chan int, 10)
	q := newQueue(t, pool, func(_ context.Context, j *queue.Job[testArgs]) error {
		worked <- j.Args.N
		return nil
	})
	run(t, q, 5*time.Second)
	unique := queue.InsertOpts{Unique: true}
	enqueue(t, pool, q, testArgs{N: 7}, unique, true)
	select {
	case n := <-worked:
		if n != 7 {
			t.Fatalf("worked %d, want 7", n)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("job not worked")
	}
	waitFor(t, "completed state", func() bool { return onlyJob(t, pool).state == "completed" })
	enqueue(t, pool, q, testArgs{N: 7}, unique, true)
	if n := countJobs(t, pool); n != 2 {
		t.Fatalf("unique job after completion: %d jobs, want 2", n)
	}
}

func TestErrorIsRetriedAndCancelIsNot(t *testing.T) {
	pool := newPool(t)
	q := newQueue(t, pool, func(_ context.Context, j *queue.Job[testArgs]) error {
		if j.Args.N == 1 {
			return errors.New("provider unavailable")
		}
		return queue.Cancel(errors.New("bad params"))
	})
	run(t, q, 5*time.Second)
	enqueue(t, pool, q, testArgs{N: 1}, queue.InsertOpts{}, true)
	enqueue(t, pool, q, testArgs{N: 2}, queue.InsertOpts{}, true)
	states := func(n int) jobRow {
		var j jobRow
		err := pool.QueryRow(context.Background(), "SELECT state, attempt FROM river_job WHERE (args->>'n')::int = $1", n).Scan(&j.state, &j.attempt)
		if err != nil {
			t.Fatal(err)
		}
		return j
	}
	waitFor(t, "retryable and cancelled jobs", func() bool {
		return states(1).state == "retryable" && states(2).state == "cancelled"
	})
	if j := states(2); j.attempt != 1 {
		t.Fatalf("cancelled job ran %d times, want 1", j.attempt)
	}
}

func TestRunWaitsForInFlightJobs(t *testing.T) {
	pool := newPool(t)
	started, release := make(chan struct{}), make(chan struct{})
	q := newQueue(t, pool, func(context.Context, *queue.Job[testArgs]) error {
		close(started)
		<-release
		return nil
	})
	stop := run(t, q, 10*time.Second)
	enqueue(t, pool, q, testArgs{N: 1}, queue.InsertOpts{}, true)
	<-started

	stopped := make(chan error, 1)
	go func() { stopped <- stop() }()
	select {
	case err := <-stopped:
		t.Fatalf("Run returned %v while a job was in flight", err)
	case <-time.After(300 * time.Millisecond):
	}
	close(release)
	if err := <-stopped; err != nil {
		t.Fatalf("Run() = %v, want nil after a graceful stop", err)
	}
	if j := onlyJob(t, pool); j.state != "completed" {
		t.Fatalf("state = %s, want completed", j.state)
	}
}

func TestRunCancelsJobsAfterShutdownTimeout(t *testing.T) {
	pool := newPool(t)
	started := make(chan struct{})
	cancelled := make(chan struct{})
	q := newQueue(t, pool, func(ctx context.Context, _ *queue.Job[testArgs]) error {
		close(started)
		<-ctx.Done()
		close(cancelled)
		return ctx.Err()
	})
	stop := run(t, q, 200*time.Millisecond)
	enqueue(t, pool, q, testArgs{N: 1}, queue.InsertOpts{}, true)
	<-started
	if err := stop(); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Run() = %v, want context.DeadlineExceeded", err)
	}
	select {
	case <-cancelled:
	default:
		t.Fatal("the job context was not cancelled")
	}
}

func TestWorkersLen(t *testing.T) {
	ws := NewWorkers()
	if ws.Len() != 0 {
		t.Fatalf("empty Len() = %d", ws.Len())
	}
	AddWorker[testArgs](ws, workerFunc(func(context.Context, *queue.Job[testArgs]) error { return nil }))
	if ws.Len() != 1 {
		t.Fatalf("Len() = %d, want 1", ws.Len())
	}
}

func newQueueWith(t *testing.T, pool *pgxpool.Pool, c queue.Config, w workerFunc) *Queue {
	t.Helper()
	ws := NewWorkers()
	AddWorker[testArgs](ws, w)
	q, err := New(pool, c, ws)
	if err != nil {
		t.Fatal(err)
	}
	return q
}

func TestAFullQueueDoesNotBlockAnother(t *testing.T) {
	pool := newPool(t)
	started, release, worked := make(chan struct{}, 1), make(chan struct{}), make(chan int, 1)
	c := queue.Config{Concurrency: 1, DefaultMaxAttempts: 1, Queues: map[string]int{"slow": 1}}
	q := newQueueWith(t, pool, c, func(_ context.Context, j *queue.Job[testArgs]) error {
		if j.Args.N < 10 {
			started <- struct{}{}
			<-release
			return nil
		}
		worked <- j.Args.N
		return nil
	})
	run(t, q, 5*time.Second)
	t.Cleanup(func() { close(release) })
	enqueue(t, pool, q, testArgs{N: 1}, queue.InsertOpts{Queue: "slow"}, true)
	enqueue(t, pool, q, testArgs{N: 2}, queue.InsertOpts{Queue: "slow"}, true)
	<-started
	enqueue(t, pool, q, testArgs{N: 10}, queue.InsertOpts{}, true)
	select {
	case <-worked:
	case <-time.After(15 * time.Second):
		t.Fatal("the default queue waits for the slow one")
	}
	if len(started) != 0 {
		t.Fatal("the slow queue runs more than its concurrency")
	}
}

func TestUniqueAcrossQueues(t *testing.T) {
	pool := newPool(t)
	q := newQueue(t, pool, nil)
	enqueue(t, pool, q, testArgs{N: 1}, queue.InsertOpts{Unique: true}, true)
	enqueue(t, pool, q, testArgs{N: 1}, queue.InsertOpts{Unique: true, Queue: "poll"}, true)
	if n := countJobs(t, pool); n != 1 {
		t.Fatalf("same unique job in two queues: %d jobs, want 1", n)
	}
}

func TestJobTimeoutCancelsTheJob(t *testing.T) {
	pool := newPool(t)
	c := cfg
	c.JobTimeout, c.RescueAfter = 200*time.Millisecond, time.Minute
	q := newQueueWith(t, pool, c, func(ctx context.Context, _ *queue.Job[testArgs]) error {
		<-ctx.Done()
		return ctx.Err()
	})
	run(t, q, 5*time.Second)
	enqueue(t, pool, q, testArgs{N: 1}, queue.InsertOpts{MaxAttempts: 1}, true)
	waitFor(t, "discarded job", func() bool { return onlyJob(t, pool).state == "discarded" })
}

// A killed worker leaves its jobs "running": one with attempts left runs again, the other gives its
// unique key back.
func TestJobsOfAKilledWorkerAreRescued(t *testing.T) {
	pool := newPool(t)
	c := cfg
	c.JobTimeout, c.RescueAfter = time.Second, 2*time.Second
	worked := make(chan int, 2)
	q := newQueueWith(t, pool, c, func(_ context.Context, j *queue.Job[testArgs]) error {
		worked <- j.Args.N
		return nil
	})
	enqueue(t, pool, q, testArgs{N: 1}, queue.InsertOpts{Unique: true}, true)
	enqueue(t, pool, q, testArgs{N: 2}, queue.InsertOpts{Unique: true, MaxAttempts: 1}, true)
	if _, err := pool.Exec(context.Background(), `
UPDATE river_job SET state = 'running', attempt = 1, attempted_at = now() - interval '3 seconds', attempted_by = '{killed}'`); err != nil {
		t.Fatal(err)
	}

	run(t, q, 5*time.Second)
	select {
	case n := <-worked:
		if n != 1 {
			t.Fatalf("job %d ran again, want job 1", n)
		}
	case <-time.After(45 * time.Second):
		t.Fatal("the job of the killed worker never ran again")
	}
	enqueue(t, pool, q, testArgs{N: 2}, queue.InsertOpts{Unique: true}, true)
	if n := countJobs(t, pool); n != 3 {
		t.Fatalf("%d jobs, want 3: the rescued job still holds its unique key", n)
	}
}
