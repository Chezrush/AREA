package metrics_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Chezrush/AREA/server/internal/engine/metrics"
)

func get(t *testing.T, h http.Handler, path string) (int, string) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, path, nil))
	return rec.Code, rec.Body.String()
}

func TestRunsAreExposedInThePrometheusFormat(t *testing.T) {
	runs := metrics.New()
	h := runs.Handler()

	_, before := get(t, h, "/metrics")
	for _, want := range []string{
		"# TYPE area_runs_total counter",
		`area_runs_total{status="succeeded"} 0`,
		`area_runs_total{status="failed"} 0`,
		"# TYPE area_run_duration_seconds histogram",
	} {
		if !strings.Contains(before, want) {
			t.Errorf("before any run, /metrics misses %q:\n%s", want, before)
		}
	}

	runs.RunFinished("succeeded", 2*time.Second)
	runs.RunFinished("succeeded", 40*time.Second)
	runs.RunFinished("failed", 90*time.Second)
	code, after := get(t, h, "/metrics")
	if code != http.StatusOK {
		t.Fatalf("GET /metrics = %d", code)
	}
	for _, want := range []string{
		`area_runs_total{status="succeeded"} 2`,
		`area_runs_total{status="failed"} 1`,
		`area_run_duration_seconds_count{status="succeeded"} 2`,
		`area_run_duration_seconds_sum{status="succeeded"} 42`,
		`area_run_duration_seconds_bucket{status="succeeded",le="5"} 1`,
		`area_run_duration_seconds_bucket{status="failed",le="60"} 0`,
		`area_run_duration_seconds_bucket{status="failed",le="120"} 1`,
	} {
		if !strings.Contains(after, want) {
			t.Errorf("/metrics misses %q:\n%s", want, after)
		}
	}
}

func TestOnlyMetricsIsServed(t *testing.T) {
	h := metrics.New().Handler()
	if code, _ := get(t, h, "/"); code != http.StatusNotFound {
		t.Errorf("GET / = %d, want 404", code)
	}
}

func TestServerServesUntilCancelled(t *testing.T) {
	ctx := context.Background()
	srv, err := metrics.Listen(ctx, "127.0.0.1:0", metrics.New().Handler(), slog.Default())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := metrics.Listen(ctx, srv.Addr(), metrics.New().Handler(), slog.Default()); err == nil {
		t.Error("Listen() on a taken address = nil, want an error")
	}

	runCtx, cancel := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() { done <- srv.Run(runCtx, time.Second) }()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+srv.Addr()+"/metrics", nil)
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
