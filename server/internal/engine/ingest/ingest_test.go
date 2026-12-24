package ingest_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel/trace"

	"github.com/Chezrush/AREA/server/internal/engine/ingest"
	"github.com/Chezrush/AREA/server/internal/engine/store/storetest"
	"github.com/Chezrush/AREA/server/internal/platform/queue"
	"github.com/Chezrush/AREA/server/internal/platform/queue/riverq"
)

func setup(t *testing.T) (*pgxpool.Pool, *ingest.Ingest) {
	t.Helper()
	pool := storetest.NewPool(t)
	q, err := riverq.New(pool, queue.Config{Concurrency: 1, DefaultMaxAttempts: 3}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return pool, ingest.New(pool, q)
}

func insertHook(ctx context.Context, t *testing.T, pool *pgxpool.Pool, enabled bool) uuid.UUID {
	t.Helper()
	id := uuid.NewV7()
	_, err := pool.Exec(ctx, `
INSERT INTO hooks (id, workflow_id, revision, user_id, workflow_version_id, trigger_node_id,
                   provider_id, trigger_id, connection_id, enabled, poll_interval, next_poll_at)
VALUES ($1, gen_random_uuid(), 1, gen_random_uuid(), gen_random_uuid(), 'trigger',
        'github', 'new_issue', gen_random_uuid(), $2, interval '1 minute', now())`, id.String(), enabled)
	if err != nil {
		t.Fatalf("insert hook: %v", err)
	}
	return id
}

func count(ctx context.Context, t *testing.T, pool *pgxpool.Pool, query string) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(ctx, query).Scan(&n); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return n
}

const (
	countEvents = `SELECT count(*) FROM hook_events`
	countRuns   = `SELECT count(*) FROM runs`
	countJobs   = `SELECT count(*) FROM river_job WHERE kind = 'engine.step'`
)

func event(id string) ingest.Event {
	return ingest.Event{ExternalID: id, OccurredAt: time.Now(), Outputs: map[string]any{"title": "Bug " + id}}
}

func TestSameEventTwentyTimesCreatesOneRun(t *testing.T) {
	ctx := context.Background()
	pool, in := setup(t)
	hook := insertHook(ctx, t, pool, true)

	created := 0
	for range 20 {
		res, err := in.Record(ctx, hook, []ingest.Event{event("42")})
		if err != nil {
			t.Fatalf("Record() = %v", err)
		}
		if res[0].Status == ingest.Created {
			created++
		}
	}
	if created != 1 {
		t.Fatalf("created %d times, want 1", created)
	}
	for q, want := range map[string]int{countEvents: 1, countRuns: 1, countJobs: 1} {
		if got := count(ctx, t, pool, q); got != want {
			t.Errorf("%s = %d, want %d", q, got, want)
		}
	}
}

func TestSameEventTwentyTimesConcurrentlyCreatesOneRun(t *testing.T) {
	ctx := context.Background()
	pool, in := setup(t)
	hook := insertHook(ctx, t, pool, true)

	var (
		wg      sync.WaitGroup
		mu      sync.Mutex
		created int
	)
	for range 20 {
		wg.Go(func() {
			res, err := in.Record(ctx, hook, []ingest.Event{event("42")})
			if err != nil {
				t.Errorf("Record() = %v", err)
				return
			}
			if res[0].Status == ingest.Created {
				mu.Lock()
				created++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	if created != 1 || count(ctx, t, pool, countRuns) != 1 || count(ctx, t, pool, countJobs) != 1 {
		t.Fatalf("created %d, runs %d, jobs %d; want 1 each", created, count(ctx, t, pool, countRuns), count(ctx, t, pool, countJobs))
	}
}

func TestResultsFollowRequestOrder(t *testing.T) {
	ctx := context.Background()
	pool, in := setup(t)
	hook := insertHook(ctx, t, pool, true)

	res, err := in.Record(ctx, hook, []ingest.Event{event("a"), event("b"), event("a")})
	if err != nil {
		t.Fatal(err)
	}
	want := []ingest.Status{ingest.Created, ingest.Created, ingest.Duplicate}
	for i, r := range res {
		if r.Status != want[i] || r.ExternalID != []string{"a", "b", "a"}[i] {
			t.Errorf("result %d = %+v, want status %d", i, r, want[i])
		}
		if (r.Status == ingest.Created) == (r.RunID == uuid.Nil()) {
			t.Errorf("result %d: run id %v with status %d", i, r.RunID, r.Status)
		}
	}
}

type failingEnqueuer struct{}

func (failingEnqueuer) EnqueueTx(context.Context, pgx.Tx, queue.JobArgs, queue.InsertOpts) error {
	return errors.New("queue down")
}

func TestEnqueueFailureLeavesNothing(t *testing.T) {
	ctx := context.Background()
	pool := storetest.NewPool(t)
	hook := insertHook(ctx, t, pool, true)

	_, err := ingest.New(pool, failingEnqueuer{}).Record(ctx, hook, []ingest.Event{event("1"), event("2")})
	if err == nil {
		t.Fatal("Record() = nil, want the enqueue error")
	}
	if e, r := count(ctx, t, pool, countEvents), count(ctx, t, pool, countRuns); e != 0 || r != 0 {
		t.Fatalf("after rollback: %d events, %d runs; want none", e, r)
	}
}

func TestDisabledHookIgnoresEvents(t *testing.T) {
	ctx := context.Background()
	pool, in := setup(t)
	hook := insertHook(ctx, t, pool, false)

	res, err := in.Record(ctx, hook, []ingest.Event{event("1")})
	if err != nil || res[0].Status != ingest.Ignored {
		t.Fatalf("Record() = %+v, %v; want Ignored", res, err)
	}
	if n := count(ctx, t, pool, countEvents); n != 0 {
		t.Fatalf("%d events stored for a disabled hook", n)
	}
}

func TestRecordErrors(t *testing.T) {
	ctx := context.Background()
	pool, in := setup(t)
	hook := insertHook(ctx, t, pool, true)

	if _, err := in.Record(ctx, uuid.NewV7(), []ingest.Event{event("1")}); !errors.Is(err, ingest.ErrHookNotFound) {
		t.Errorf("unknown hook: %v", err)
	}
	if _, err := in.Record(ctx, hook, []ingest.Event{{OccurredAt: time.Now()}}); !errors.Is(err, ingest.ErrInvalidEvent) {
		t.Errorf("empty external id: %v", err)
	}
	if _, err := in.Record(ctx, hook, []ingest.Event{{ExternalID: "x", Outputs: map[string]any{"f": func() {}}}}); err == nil {
		t.Error("unencodable outputs: want an error")
	}
	pool.Close()
	if _, err := in.Record(ctx, hook, []ingest.Event{event("1")}); err == nil {
		t.Error("closed pool: want an error")
	}
}

// The run records the trace of whoever brought its event, and none when there is no trace.
func TestARunRecordsItsTrace(t *testing.T) {
	sc := trace.NewSpanContext(trace.SpanContextConfig{TraceID: trace.TraceID{0x0a}, SpanID: trace.SpanID{0x0b}})
	for name, tt := range map[string]struct {
		span trace.SpanContext
		want string
	}{
		"traced":   {sc, "0a000000000000000000000000000000"},
		"no trace": {trace.SpanContext{}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			pool, in := setup(t)
			hook := insertHook(context.Background(), t, pool, true)
			if _, err := in.Record(trace.ContextWithSpanContext(context.Background(), tt.span), hook, []ingest.Event{event("1")}); err != nil {
				t.Fatal(err)
			}
			var got, viewed *string
			err := pool.QueryRow(context.Background(),
				`SELECT r.trace_id, h.trace_id FROM runs r JOIN stats_run_history h ON h.run_id = r.id`).Scan(&got, &viewed)
			if err != nil {
				t.Fatal(err)
			}
			for column, v := range map[string]*string{"runs": got, "stats_run_history": viewed} {
				if (v == nil) != (tt.want == "") || (v != nil && *v != tt.want) {
					t.Errorf("trace_id of %s = %v, want %q", column, v, tt.want)
				}
			}
		})
	}
}
