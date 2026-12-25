package riverq

import (
	"context"
	"testing"
	"time"

	"github.com/Chezrush/AREA/server/internal/platform/queue"
)

type attemptArgs struct {
	Attempt int `json:"attempt,omitempty"`
}

func (attemptArgs) Kind() string { return "attempt" }

func TestStatsCountsJobsByKindAndState(t *testing.T) {
	ctx := context.Background()
	pool := newPool(t)
	q := newQueue(t, pool, nil)
	later := queue.InsertOpts{ScheduledAt: time.Now().Add(time.Hour)}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, j := range []struct {
		args queue.JobArgs
		opts queue.InsertOpts
	}{
		{testArgs{N: 1}, queue.InsertOpts{}},
		{testArgs{N: 2}, queue.InsertOpts{}},
		{testArgs{N: 3}, later},
		{attemptArgs{Attempt: 1}, later},
		{attemptArgs{Attempt: 2}, later},
	} {
		if err := q.EnqueueTx(ctx, tx, j.args, j.opts); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE river_job SET scheduled_at = now() - interval '1 hour' WHERE args->>'n' = '1'`); err != nil {
		t.Fatal(err)
	}

	stats, err := q.Stats(ctx)
	if err != nil {
		t.Fatal(err)
	}
	counts := map[[2]string]int64{}
	var age time.Duration
	for _, s := range stats {
		counts[[2]string{s.Kind, s.State}] = s.Count
		if s.State == queue.StateAvailable {
			age = s.OldestAge
		} else if s.OldestAge != 0 {
			t.Errorf("%s %s: age %v, want none", s.Kind, s.State, s.OldestAge)
		}
	}
	want := map[[2]string]int64{
		{"test", queue.StateAvailable}:         2,
		{"test", queue.StateScheduled}:         1,
		{"attempt", queue.StateScheduled}:      1,
		{"attempt", queue.StateRetryScheduled}: 1,
	}
	if len(counts) != len(want) {
		t.Fatalf("Stats() = %+v, want %v", stats, want)
	}
	for k, n := range want {
		if counts[k] != n {
			t.Errorf("%v = %d, want %d", k, counts[k], n)
		}
	}
	if age < time.Hour || age > time.Hour+time.Minute {
		t.Errorf("oldest available = %v, want about an hour", age)
	}

	if _, err := pool.Exec(ctx, `UPDATE river_job SET state = 'completed', finalized_at = now()`); err != nil {
		t.Fatal(err)
	}
	if stats, err = q.Stats(ctx); err != nil || len(stats) != 0 {
		t.Fatalf("Stats() of completed jobs = %+v, %v, want none", stats, err)
	}
}

func TestStatsFailsWithoutItsDatabase(t *testing.T) {
	pool := newPool(t)
	q := newQueue(t, pool, nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := q.Stats(ctx); err == nil {
		t.Fatal("Stats() = nil error, want one")
	}
}
