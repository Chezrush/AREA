package memq

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/Chezrush/AREA/server/internal/platform/queue"
)

type pollArgs struct {
	HookID string `json:"hook_id"`
}

func (pollArgs) Kind() string { return "poll" }

type stepArgs struct {
	RunID string `json:"run_id"`
}

func (stepArgs) Kind() string { return "step" }

// workerFunc adapts a function to queue.Worker.
type workerFunc[T queue.JobArgs] func(context.Context, *queue.Job[T]) error

func (f workerFunc[T]) Work(ctx context.Context, job *queue.Job[T]) error { return f(ctx, job) }

func newQueue(t *testing.T, maxAttempts int) *Queue {
	t.Helper()
	q, err := New(queue.Config{Concurrency: 1, DefaultMaxAttempts: maxAttempts})
	if err != nil {
		t.Fatal(err)
	}
	return q
}

func enqueue(t *testing.T, q *Queue, args queue.JobArgs, opts queue.InsertOpts) {
	t.Helper()
	if err := q.EnqueueTx(context.Background(), nil, args, opts); err != nil {
		t.Fatalf("EnqueueTx(%v) error: %v", args, err)
	}
}

func drain(t *testing.T, q *Queue) {
	t.Helper()
	if err := q.Drain(context.Background()); err != nil {
		t.Fatalf("Drain error: %v", err)
	}
}

func TestNewRejectsInvalidConfig(t *testing.T) {
	if _, err := New(queue.Config{}); err == nil {
		t.Fatal("New(zero config) error = nil")
	}
}

func TestDrainRunsJobsInOrder(t *testing.T) {
	q := newQueue(t, 3)
	var got []string
	AddWorker(q, workerFunc[pollArgs](func(_ context.Context, j *queue.Job[pollArgs]) error {
		got = append(got, j.Args.HookID)
		return nil
	}))
	enqueue(t, q, pollArgs{HookID: "a"}, queue.InsertOpts{})
	enqueue(t, q, pollArgs{HookID: "b"}, queue.InsertOpts{})
	if q.Pending() != 2 {
		t.Fatalf("Pending() = %d, want 2", q.Pending())
	}
	drain(t, q)
	if want := []string{"a", "b"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("ran %v, want %v", got, want)
	}
	if q.Pending() != 0 || len(q.Discarded()) != 0 {
		t.Fatalf("after drain: pending %d, discarded %v", q.Pending(), q.Discarded())
	}
}

func TestUniqueJobIsEnqueuedOnce(t *testing.T) {
	q := newQueue(t, 3)
	unique := queue.InsertOpts{Unique: true}
	enqueue(t, q, pollArgs{HookID: "a"}, unique)
	enqueue(t, q, pollArgs{HookID: "a"}, unique)
	if q.Pending() != 1 {
		t.Fatalf("same unique job twice: Pending() = %d, want 1", q.Pending())
	}
	enqueue(t, q, pollArgs{HookID: "b"}, unique)
	enqueue(t, q, stepArgs{RunID: "a"}, unique)
	if q.Pending() != 3 {
		t.Fatalf("other args or kind: Pending() = %d, want 3", q.Pending())
	}
	enqueue(t, q, pollArgs{HookID: "c"}, queue.InsertOpts{})
	enqueue(t, q, pollArgs{HookID: "c"}, queue.InsertOpts{})
	if q.Pending() != 5 {
		t.Fatalf("non-unique jobs: Pending() = %d, want 5", q.Pending())
	}
}

func TestUniqueJobCanBeEnqueuedAgainOnceFinished(t *testing.T) {
	q := newQueue(t, 3)
	runs := 0
	AddWorker(q, workerFunc[pollArgs](func(context.Context, *queue.Job[pollArgs]) error {
		runs++
		return nil
	}))
	unique := queue.InsertOpts{Unique: true}
	enqueue(t, q, pollArgs{HookID: "a"}, unique)
	drain(t, q)
	enqueue(t, q, pollArgs{HookID: "a"}, unique)
	drain(t, q)
	if runs != 2 {
		t.Fatalf("runs = %d, want 2", runs)
	}
}

func TestUniqueCountsTheRunningJob(t *testing.T) {
	q := newQueue(t, 3)
	runs := 0
	AddWorker(q, workerFunc[pollArgs](func(ctx context.Context, j *queue.Job[pollArgs]) error {
		runs++
		return q.EnqueueTx(ctx, nil, j.Args, queue.InsertOpts{Unique: true})
	}))
	enqueue(t, q, pollArgs{HookID: "a"}, queue.InsertOpts{Unique: true})
	drain(t, q)
	if runs != 1 {
		t.Fatalf("a running unique job re-enqueued itself: runs = %d, want 1", runs)
	}
}

func TestJobEnqueuesAFollowUp(t *testing.T) {
	q := newQueue(t, 3)
	var got []string
	AddWorker(q, workerFunc[pollArgs](func(ctx context.Context, j *queue.Job[pollArgs]) error {
		got = append(got, "poll "+j.Args.HookID)
		return q.EnqueueTx(ctx, nil, stepArgs{RunID: "r1"}, queue.InsertOpts{Unique: true})
	}))
	AddWorker(q, workerFunc[stepArgs](func(_ context.Context, j *queue.Job[stepArgs]) error {
		got = append(got, "step "+j.Args.RunID)
		return nil
	}))
	enqueue(t, q, pollArgs{HookID: "a"}, queue.InsertOpts{})
	drain(t, q)
	if want := []string{"poll a", "step r1"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("ran %v, want %v", got, want)
	}
}

func TestFailedJobIsRetriedUntilItSucceeds(t *testing.T) {
	q := newQueue(t, 3)
	var attempts []int
	var ids []int64
	AddWorker(q, workerFunc[stepArgs](func(_ context.Context, j *queue.Job[stepArgs]) error {
		attempts = append(attempts, j.Attempt)
		ids = append(ids, j.ID)
		if j.MaxAttempts != 3 {
			t.Errorf("MaxAttempts = %d, want the default 3", j.MaxAttempts)
		}
		if j.Attempt < 3 {
			return errors.New("provider unavailable")
		}
		return nil
	}))
	enqueue(t, q, stepArgs{RunID: "r1"}, queue.InsertOpts{})
	drain(t, q)
	if want := []int{1, 2, 3}; !reflect.DeepEqual(attempts, want) {
		t.Fatalf("attempts = %v, want %v", attempts, want)
	}
	if ids[0] != ids[1] || ids[1] != ids[2] {
		t.Fatalf("job ID changed across attempts: %v", ids)
	}
	if len(q.Discarded()) != 0 {
		t.Fatalf("discarded %v, want none", q.Discarded())
	}
}

func TestJobIsDiscardedAfterItsLastAttempt(t *testing.T) {
	q := newQueue(t, 3)
	failure := errors.New("provider unavailable")
	runs := 0
	AddWorker(q, workerFunc[stepArgs](func(context.Context, *queue.Job[stepArgs]) error {
		runs++
		return failure
	}))
	enqueue(t, q, stepArgs{RunID: "r1"}, queue.InsertOpts{MaxAttempts: 2})
	drain(t, q)
	if runs != 2 {
		t.Fatalf("runs = %d, want MaxAttempts 2", runs)
	}
	d := q.Discarded()
	if len(d) != 1 || d[0].Kind != "step" || d[0].Attempts != 2 || !errors.Is(d[0].Err, failure) {
		t.Fatalf("Discarded() = %+v", d)
	}
}

func TestCancelStopsRetries(t *testing.T) {
	q := newQueue(t, 5)
	runs := 0
	AddWorker(q, workerFunc[stepArgs](func(context.Context, *queue.Job[stepArgs]) error {
		runs++
		return queue.Cancel(errors.New("bad params"))
	}))
	enqueue(t, q, stepArgs{RunID: "r1"}, queue.InsertOpts{})
	drain(t, q)
	if runs != 1 {
		t.Fatalf("runs = %d, want 1", runs)
	}
	if d := q.Discarded(); len(d) != 1 || d[0].Attempts != 1 || !queue.IsCancel(d[0].Err) {
		t.Fatalf("Discarded() = %+v", d)
	}
}

func TestDrainFailsOnUnknownKind(t *testing.T) {
	q := newQueue(t, 3)
	enqueue(t, q, pollArgs{HookID: "a"}, queue.InsertOpts{})
	if err := q.Drain(context.Background()); err == nil {
		t.Fatal("Drain with no worker for the kind: error = nil")
	}
}

func TestDrainStopsOnDoneContext(t *testing.T) {
	q := newQueue(t, 3)
	AddWorker(q, workerFunc[pollArgs](func(context.Context, *queue.Job[pollArgs]) error { return nil }))
	enqueue(t, q, pollArgs{HookID: "a"}, queue.InsertOpts{})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := q.Drain(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("Drain(canceled ctx) = %v, want context.Canceled", err)
	}
}

type badArgs struct {
	C chan int
}

func (badArgs) Kind() string { return "bad" }

func TestEnqueueRejectsArgsThatCannotBeEncoded(t *testing.T) {
	q := newQueue(t, 3)
	if err := q.EnqueueTx(context.Background(), nil, badArgs{C: make(chan int)}, queue.InsertOpts{Unique: true}); err == nil {
		t.Fatal("EnqueueTx(unencodable args) error = nil")
	}
}
