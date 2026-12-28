package metrics_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Chezrush/AREA/server/internal/engine/metrics"
	"github.com/Chezrush/AREA/server/internal/engine/store/db"
	"github.com/Chezrush/AREA/server/internal/engine/store/storetest"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
	"github.com/Chezrush/AREA/server/internal/platform/queue"
)

func get(t *testing.T, h http.Handler, path string) (int, string) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, path, nil))
	return rec.Code, rec.Body.String()
}

// reader counts its calls, and can be made to fail.
type reader struct {
	calls int
	err   error
}

func (r *reader) ReadRunStats(context.Context) ([]db.ReadRunStatsRow, error) {
	r.calls++
	return []db.ReadRunStatsRow{{Status: "failed", Le: 1}}, r.err
}

// jobs is a queue with fixed figures, that can be made to fail.
type jobs struct {
	stats []queue.JobStat
	err   error
}

func (j *jobs) Stats(context.Context) ([]queue.JobStat, error) { return j.stats, j.err }

var kinds = []string{"engine.step", "engine.poll"}

// finishRun records a run that ended with status after d.
func finishRun(t *testing.T, pool *pgxpool.Pool, status string, d time.Duration) {
	t.Helper()
	_, err := pool.Exec(t.Context(), `
WITH h AS (
    INSERT INTO hooks (id, workflow_id, revision, user_id, workflow_version_id, trigger_node_id,
                       provider_id, trigger_id, enabled, poll_interval, next_poll_at)
    VALUES (gen_random_uuid(), gen_random_uuid(), 1, gen_random_uuid(), gen_random_uuid(), 'trigger',
            'github', 'new_issue', true, interval '1 minute', now())
    RETURNING id
), e AS (
    INSERT INTO hook_events (id, hook_id, external_id, occurred_at)
    SELECT gen_random_uuid(), id, 'evt-1', now() FROM h
    RETURNING id
)
INSERT INTO runs (id, workflow_id, workflow_version_id, user_id, hook_event_id, status, created_at, finished_at)
SELECT gen_random_uuid(), gen_random_uuid(), gen_random_uuid(), gen_random_uuid(), id, $1,
       now() - make_interval(secs => $2), now()
FROM e`, status, d.Seconds())
	if err != nil {
		t.Fatalf("insert run: %v", err)
	}
}

func TestRunsAreReadFromTheDatabaseInThePrometheusFormat(t *testing.T) {
	pool := storetest.NewPool(t)
	newHandler := func() http.Handler {
		return metrics.New(db.New(pool), &jobs{}, nil, clock.System{}, 0, slog.New(slog.DiscardHandler)).Handler()
	}
	h := newHandler()

	_, before := get(t, h, "/metrics")
	for _, want := range []string{
		"# TYPE area_runs_total counter",
		`area_runs_total{status="succeeded"} 0`,
		`area_runs_total{status="failed"} 0`,
		"# TYPE area_run_duration_seconds histogram",
		`area_run_duration_seconds_count{status="failed"} 0`,
	} {
		if !strings.Contains(before, want) {
			t.Errorf("before any run, /metrics misses %q:\n%s", want, before)
		}
	}

	finishRun(t, pool, "succeeded", 2*time.Second)
	finishRun(t, pool, "succeeded", 40*time.Second)
	finishRun(t, pool, "failed", 90*time.Second)
	want := []string{
		`area_runs_total{status="succeeded"} 2`,
		`area_runs_total{status="failed"} 1`,
		`area_run_duration_seconds_count{status="succeeded"} 2`,
		`area_run_duration_seconds_sum{status="succeeded"} 42`,
		`area_run_duration_seconds_bucket{status="succeeded",le="5"} 1`,
		`area_run_duration_seconds_bucket{status="failed",le="60"} 0`,
		`area_run_duration_seconds_bucket{status="failed",le="120"} 1`,
	}
	// A second handler stands for the process after a restart.
	for name, handler := range map[string]http.Handler{"running": h, "restarted": newHandler()} {
		code, after := get(t, handler, "/metrics")
		if code != http.StatusOK {
			t.Fatalf("%s: GET /metrics = %d", name, code)
		}
		for _, w := range want {
			if !strings.Contains(after, w) {
				t.Errorf("%s: /metrics misses %q:\n%s", name, w, after)
			}
		}
	}
}

func TestScrapesAreCachedAndAFailedReadFailsTheScrape(t *testing.T) {
	clk := clock.NewFake(time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC))
	r := &reader{}
	h := metrics.New(r, &jobs{}, kinds, clk, time.Minute, slog.New(slog.DiscardHandler)).Handler()

	get(t, h, "/metrics")
	get(t, h, "/metrics")
	if r.calls != 1 {
		t.Fatalf("reads within the ttl = %d, want 1", r.calls)
	}
	clk.Advance(time.Minute)
	r.err = errors.New("boom")
	code, body := get(t, h, "/metrics")
	if code != http.StatusInternalServerError || strings.Contains(body, "boom") {
		t.Fatalf("failed read: GET /metrics = %d, %q", code, body)
	}
	get(t, h, "/metrics")
	if r.calls != 2 {
		t.Fatalf("reads after a failure within the ttl = %d, want 2", r.calls)
	}
}

func TestQueueMetrics(t *testing.T) {
	q := &jobs{stats: []queue.JobStat{
		{Kind: "engine.step", State: queue.StateAvailable, Count: 3, OldestAge: 90 * time.Second},
		{Kind: "engine.step", State: queue.StateRetryScheduled, Count: 2},
	}}
	code, body := get(t, metrics.New(&reader{}, q, kinds, clock.System{}, 0, slog.New(slog.DiscardHandler)).Handler(), "/metrics")
	if code != http.StatusOK {
		t.Fatalf("GET /metrics = %d", code)
	}
	for _, want := range []string{
		"# TYPE area_queue_jobs gauge",
		`area_queue_jobs{kind="engine.step",state="available"} 3`,
		`area_queue_jobs{kind="engine.step",state="retry_scheduled"} 2`,
		`area_queue_jobs{kind="engine.step",state="scheduled"} 0`,
		`area_queue_jobs{kind="engine.poll",state="available"} 0`,
		`area_queue_oldest_available_age_seconds{kind="engine.step"} 90`,
		`area_queue_oldest_available_age_seconds{kind="engine.poll"} 0`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("/metrics misses %q:\n%s", want, body)
		}
	}
}

func TestAFailedQueueReadFailsTheScrape(t *testing.T) {
	h := metrics.New(&reader{}, &jobs{err: errors.New("boom")}, kinds, clock.System{}, 0, slog.New(slog.DiscardHandler)).Handler()
	if code, body := get(t, h, "/metrics"); code != http.StatusInternalServerError || strings.Contains(body, "boom") {
		t.Fatalf("GET /metrics = %d, %q", code, body)
	}
}

func TestOnlyMetricsIsServed(t *testing.T) {
	h := metrics.New(&reader{}, &jobs{}, kinds, clock.System{}, 0, slog.New(slog.DiscardHandler)).Handler()
	if code, _ := get(t, h, "/"); code != http.StatusNotFound {
		t.Errorf("GET / = %d, want 404", code)
	}
}

func TestServerServesUntilCancelled(t *testing.T) {
	ctx := context.Background()
	srv, err := metrics.Listen(ctx, "127.0.0.1:0", metrics.New(&reader{}, &jobs{}, kinds, clock.System{}, 0, slog.New(slog.DiscardHandler)).Handler(), slog.Default())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := metrics.Listen(ctx, srv.Addr(), metrics.New(&reader{}, &jobs{}, kinds, clock.System{}, 0, slog.New(slog.DiscardHandler)).Handler(), slog.Default()); err == nil {
		t.Error("Listen() on a taken address = nil, want an error")
	}

	runCtx, cancel := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() { done <- srv.Run(runCtx, time.Second) }()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+srv.Addr()+"/metrics", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil || !strings.Contains(string(body), "area_runs_total") {
		t.Fatalf("GET /metrics = %q, %v", body, err)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run() = %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run() did not return once cancelled")
	}
}
