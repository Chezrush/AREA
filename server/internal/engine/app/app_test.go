package app

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"
	"uuid"

	"google.golang.org/grpc"

	"github.com/Chezrush/AREA/server/internal/engine/jobs"
	"github.com/Chezrush/AREA/server/internal/engine/store/storetest"
	"github.com/Chezrush/AREA/server/internal/platform/pgtest"
	"github.com/Chezrush/AREA/server/internal/platform/queue"
	"github.com/Chezrush/AREA/server/internal/platform/queue/riverq"
	"github.com/Chezrush/AREA/server/internal/platform/service"
)

func TestConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     Config
		wantErr bool
	}{
		{name: "defaults", cfg: Config{PollConcurrency: 1, WorkerConcurrency: 10, JobMaxAttempts: 5, PollInterval: time.Minute, SchedulerTick: 5 * time.Second, SchedulerBatch: 100, ConnectorTimeout: time.Second, PollConflictRetries: 3, WorkflowTimeout: time.Second, StepMaxAttempts: 3, StepRetryDelay: time.Second, StepRetryFactor: 2, StepRetryMaxDelay: time.Minute, MetricsAddr: ":9464"}},
		{name: "one worker", cfg: Config{PollConcurrency: 1, WorkerConcurrency: 1, JobMaxAttempts: 1, PollInterval: time.Second, SchedulerTick: 100 * time.Millisecond, SchedulerBatch: 1, ConnectorTimeout: time.Second, PollConflictRetries: 3, WorkflowTimeout: time.Second, StepMaxAttempts: 3, StepRetryDelay: time.Second, StepRetryFactor: 2, StepRetryMaxDelay: time.Minute, MetricsAddr: ":9464"}},
		{name: "zero concurrency", cfg: Config{PollConcurrency: 1, WorkerConcurrency: 0, JobMaxAttempts: 5, PollInterval: time.Minute, SchedulerTick: 5 * time.Second, SchedulerBatch: 100, ConnectorTimeout: time.Second, PollConflictRetries: 3, WorkflowTimeout: time.Second, StepMaxAttempts: 3, StepRetryDelay: time.Second, StepRetryFactor: 2, StepRetryMaxDelay: time.Minute, MetricsAddr: ":9464"}, wantErr: true},
		{name: "negative concurrency", cfg: Config{PollConcurrency: 1, WorkerConcurrency: -1, JobMaxAttempts: 5, PollInterval: time.Minute, SchedulerTick: 5 * time.Second, SchedulerBatch: 100, ConnectorTimeout: time.Second, PollConflictRetries: 3, WorkflowTimeout: time.Second, StepMaxAttempts: 3, StepRetryDelay: time.Second, StepRetryFactor: 2, StepRetryMaxDelay: time.Minute, MetricsAddr: ":9464"}, wantErr: true},
		{name: "zero poll concurrency", cfg: Config{WorkerConcurrency: 10, JobMaxAttempts: 5, PollInterval: time.Minute, SchedulerTick: 5 * time.Second, SchedulerBatch: 100, ConnectorTimeout: time.Second, PollConflictRetries: 3, WorkflowTimeout: time.Second, StepMaxAttempts: 3, StepRetryDelay: time.Second, StepRetryFactor: 2, StepRetryMaxDelay: time.Minute, MetricsAddr: ":9464"}, wantErr: true},
		{name: "zero attempts", cfg: Config{PollConcurrency: 1, WorkerConcurrency: 10, JobMaxAttempts: 0, PollInterval: time.Minute, SchedulerTick: 5 * time.Second, SchedulerBatch: 100, ConnectorTimeout: time.Second, PollConflictRetries: 3, WorkflowTimeout: time.Second, StepMaxAttempts: 3, StepRetryDelay: time.Second, StepRetryFactor: 2, StepRetryMaxDelay: time.Minute, MetricsAddr: ":9464"}, wantErr: true},
		{name: "tick under 100ms", cfg: Config{PollConcurrency: 1, WorkerConcurrency: 10, JobMaxAttempts: 5, PollInterval: time.Minute, SchedulerTick: 10 * time.Millisecond, SchedulerBatch: 100, ConnectorTimeout: time.Second, PollConflictRetries: 3, WorkflowTimeout: time.Second, StepMaxAttempts: 3, StepRetryDelay: time.Second, StepRetryFactor: 2, StepRetryMaxDelay: time.Minute, MetricsAddr: ":9464"}, wantErr: true},
		{name: "zero batch", cfg: Config{PollConcurrency: 1, WorkerConcurrency: 10, JobMaxAttempts: 5, PollInterval: time.Minute, SchedulerTick: 5 * time.Second, SchedulerBatch: 0, ConnectorTimeout: time.Second, PollConflictRetries: 3, WorkflowTimeout: time.Second, StepMaxAttempts: 3, StepRetryDelay: time.Second, StepRetryFactor: 2, StepRetryMaxDelay: time.Minute, MetricsAddr: ":9464"}, wantErr: true},
		{name: "batch too large", cfg: Config{PollConcurrency: 1, WorkerConcurrency: 10, JobMaxAttempts: 5, PollInterval: time.Minute, SchedulerTick: 5 * time.Second, SchedulerBatch: 10001, ConnectorTimeout: time.Second, PollConflictRetries: 3, WorkflowTimeout: time.Second, StepMaxAttempts: 3, StepRetryDelay: time.Second, StepRetryFactor: 2, StepRetryMaxDelay: time.Minute, MetricsAddr: ":9464"}, wantErr: true},
		{name: "no connector timeout", cfg: Config{PollConcurrency: 1, WorkerConcurrency: 10, JobMaxAttempts: 5, PollInterval: time.Minute, SchedulerTick: 5 * time.Second, SchedulerBatch: 100, PollConflictRetries: 3, WorkflowTimeout: time.Second, StepMaxAttempts: 3, StepRetryDelay: time.Second, StepRetryFactor: 2, StepRetryMaxDelay: time.Minute, MetricsAddr: ":9464"}, wantErr: true},
		{name: "no workflow timeout", cfg: Config{PollConcurrency: 1, WorkerConcurrency: 10, JobMaxAttempts: 5, PollInterval: time.Minute, SchedulerTick: 5 * time.Second, SchedulerBatch: 100, ConnectorTimeout: time.Second, PollConflictRetries: 3, StepMaxAttempts: 3, StepRetryDelay: time.Second, StepRetryFactor: 2, StepRetryMaxDelay: time.Minute, MetricsAddr: ":9464"}, wantErr: true},
		{name: "no conflict retry", cfg: Config{PollConcurrency: 1, WorkerConcurrency: 10, JobMaxAttempts: 5, PollInterval: time.Minute, SchedulerTick: 5 * time.Second, SchedulerBatch: 100, ConnectorTimeout: time.Second, WorkflowTimeout: time.Second, StepMaxAttempts: 3, StepRetryDelay: time.Second, StepRetryFactor: 2, StepRetryMaxDelay: time.Minute, MetricsAddr: ":9464"}, wantErr: true},
		{name: "too many conflict retries", cfg: Config{PollConcurrency: 1, WorkerConcurrency: 10, JobMaxAttempts: 5, PollInterval: time.Minute, SchedulerTick: 5 * time.Second, SchedulerBatch: 100, ConnectorTimeout: time.Second, PollConflictRetries: 11, WorkflowTimeout: time.Second, StepMaxAttempts: 3, StepRetryDelay: time.Second, StepRetryFactor: 2, StepRetryMaxDelay: time.Minute, MetricsAddr: ":9464"}, wantErr: true},
		{name: "zero step attempts", cfg: Config{PollConcurrency: 1, WorkerConcurrency: 10, JobMaxAttempts: 5, PollInterval: time.Minute, SchedulerTick: 5 * time.Second, SchedulerBatch: 100, ConnectorTimeout: time.Second, PollConflictRetries: 3, WorkflowTimeout: time.Second, StepMaxAttempts: 0, StepRetryDelay: time.Second, StepRetryFactor: 2, StepRetryMaxDelay: time.Minute, MetricsAddr: ":9464"}, wantErr: true},
		{name: "too many step attempts", cfg: Config{PollConcurrency: 1, WorkerConcurrency: 10, JobMaxAttempts: 5, PollInterval: time.Minute, SchedulerTick: 5 * time.Second, SchedulerBatch: 100, ConnectorTimeout: time.Second, PollConflictRetries: 3, WorkflowTimeout: time.Second, StepMaxAttempts: 21, StepRetryDelay: time.Second, StepRetryFactor: 2, StepRetryMaxDelay: time.Minute, MetricsAddr: ":9464"}, wantErr: true},
		{name: "no retry delay", cfg: Config{PollConcurrency: 1, WorkerConcurrency: 10, JobMaxAttempts: 5, PollInterval: time.Minute, SchedulerTick: 5 * time.Second, SchedulerBatch: 100, ConnectorTimeout: time.Second, PollConflictRetries: 3, WorkflowTimeout: time.Second, StepMaxAttempts: 3, StepRetryFactor: 2, StepRetryMaxDelay: time.Minute, MetricsAddr: ":9464"}, wantErr: true},
		{name: "max delay under delay", cfg: Config{PollConcurrency: 1, WorkerConcurrency: 10, JobMaxAttempts: 5, PollInterval: time.Minute, SchedulerTick: 5 * time.Second, SchedulerBatch: 100, ConnectorTimeout: time.Second, PollConflictRetries: 3, WorkflowTimeout: time.Second, StepMaxAttempts: 3, StepRetryDelay: time.Minute, StepRetryFactor: 2, StepRetryMaxDelay: time.Second, MetricsAddr: ":9464"}, wantErr: true},
		{name: "shrinking delays", cfg: Config{PollConcurrency: 1, WorkerConcurrency: 10, JobMaxAttempts: 5, PollInterval: time.Minute, SchedulerTick: 5 * time.Second, SchedulerBatch: 100, ConnectorTimeout: time.Second, PollConflictRetries: 3, WorkflowTimeout: time.Second, StepMaxAttempts: 3, StepRetryDelay: time.Second, StepRetryFactor: 0.5, StepRetryMaxDelay: time.Minute, MetricsAddr: ":9464"}, wantErr: true},
		{name: "no metrics address", cfg: Config{PollConcurrency: 1, WorkerConcurrency: 10, JobMaxAttempts: 5, PollInterval: time.Minute, SchedulerTick: 5 * time.Second, SchedulerBatch: 100, ConnectorTimeout: time.Second, PollConflictRetries: 3, WorkflowTimeout: time.Second, StepMaxAttempts: 3, StepRetryDelay: time.Second, StepRetryFactor: 2, StepRetryMaxDelay: time.Minute}, wantErr: true},
		{name: "negative metrics cache", cfg: Config{PollConcurrency: 1, WorkerConcurrency: 10, JobMaxAttempts: 5, PollInterval: time.Minute, SchedulerTick: 5 * time.Second, SchedulerBatch: 100, ConnectorTimeout: time.Second, PollConflictRetries: 3, WorkflowTimeout: time.Second, StepMaxAttempts: 3, StepRetryDelay: time.Second, StepRetryFactor: 2, StepRetryMaxDelay: time.Minute, MetricsAddr: ":9464", MetricsCacheTTL: -time.Second}, wantErr: true},
		{name: "poll interval under 1s", cfg: Config{PollConcurrency: 1, WorkerConcurrency: 10, JobMaxAttempts: 5, PollInterval: 500 * time.Millisecond, SchedulerTick: 5 * time.Second, SchedulerBatch: 100, ConnectorTimeout: time.Second, PollConflictRetries: 3, WorkflowTimeout: time.Second, StepMaxAttempts: 3, StepRetryDelay: time.Second, StepRetryFactor: 2, StepRetryMaxDelay: time.Minute, MetricsAddr: ":9464"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.cfg.Validate(); (err != nil) != tt.wantErr {
				t.Fatalf("Validate() = %v, want error %t", err, tt.wantErr)
			}
		})
	}
}

func TestJobTimeoutCoversTheLongestJob(t *testing.T) {
	for name, tt := range map[string]struct {
		cfg  Config
		want time.Duration
	}{
		"poll with conflicts": {Config{ConnectorTimeout: 30 * time.Second, PollConflictRetries: 3, WorkflowTimeout: 5 * time.Second}, 105 * time.Second},
		"step":                {Config{ConnectorTimeout: 30 * time.Second, PollConflictRetries: 1, WorkflowTimeout: 5 * time.Second}, 50 * time.Second},
	} {
		if q := tt.cfg.queue(); q.JobTimeout != tt.want || q.RescueAfter != tt.want+time.Minute {
			t.Errorf("%s: job timeout %s, rescue after %s, want %s and one more minute", name, q.JobTimeout, q.RescueAfter, tt.want)
		}
	}
}

// Before the poll queue existed, every job went to the default one.
func TestWorkerRunsPollsOfBothQueuesAndSteps(t *testing.T) {
	ctx := context.Background()
	pool := storetest.NewPool(t)
	enqueuer, err := riverq.New(pool, queue.Config{Concurrency: 1, DefaultMaxAttempts: 1}, nil)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	// Unknown hooks and runs: the handlers have nothing to do and the jobs complete.
	for _, j := range []struct {
		args  queue.JobArgs
		queue string
	}{
		{jobs.PollArgs{HookID: uuid.NewV7().String()}, ""},
		{jobs.PollArgs{HookID: uuid.NewV7().String()}, jobs.PollQueue},
		{jobs.StepArgs{RunID: uuid.NewV7().String(), NodeID: "trigger"}, ""},
	} {
		if err := enqueuer.EnqueueTx(ctx, tx, j.args, queue.InsertOpts{Unique: true, Queue: j.queue}); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	proc, err := Setup(ctx, service.Runtime{Mode: "worker", EnvPrefix: "TEST_", DatabaseURL: pool.Config().ConnString(), ShutdownTimeout: time.Second, Logger: slog.New(slog.DiscardHandler)})
	if err != nil {
		t.Fatal(err)
	}
	defer proc.Close()
	runCtx, cancel := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() { done <- proc.Run(runCtx) }()
	defer func() {
		cancel()
		if err := <-done; err != nil {
			t.Errorf("Run() = %v", err)
		}
	}()

	completed := 0
	for deadline := time.Now().Add(15 * time.Second); completed < 3 && time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM river_job WHERE state = 'completed'`).Scan(&completed); err != nil {
			t.Fatal(err)
		}
	}
	if completed != 3 {
		t.Fatalf("%d jobs completed, want 3", completed)
	}
}

func TestSetupRefusesBadConcurrency(t *testing.T) {
	t.Setenv("TEST_WORKER_CONCURRENCY", "0")
	_, err := Setup(context.Background(), service.Runtime{Mode: "worker", EnvPrefix: "TEST_", Logger: slog.Default()})
	if err == nil {
		t.Fatal("Setup() = nil, want an error")
	}
}

func TestSetupWorkerRequiresDatabase(t *testing.T) {
	_, err := Setup(context.Background(), service.Runtime{Mode: "worker", EnvPrefix: "TEST_", Logger: slog.Default()})
	if err == nil {
		t.Fatal("Setup() = nil, want an error without DATABASE_URL")
	}
}

func TestSetupWorkerLogsConcurrencyAndStops(t *testing.T) {
	t.Setenv("TEST_WORKER_CONCURRENCY", "7")
	t.Setenv("TEST_POLL_CONCURRENCY", "4")
	url := storetest.NewPool(t).Config().ConnString()
	var logs bytes.Buffer
	rt := service.Runtime{Mode: "worker", EnvPrefix: "TEST_", DatabaseURL: url, ShutdownTimeout: time.Second, Logger: slog.New(slog.NewTextHandler(&logs, nil))}

	proc, err := Setup(context.Background(), rt)
	if err != nil {
		t.Fatalf("Setup() = %v", err)
	}
	defer proc.Close()
	if !strings.Contains(logs.String(), " concurrency=7 poll_concurrency=4 job_timeout=1m45s rescue_after=2m45s") || !strings.Contains(logs.String(), "job_kinds=2") {
		t.Fatalf("startup log %q does not show the concurrency", logs.String())
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- proc.Run(ctx) }()
	cancel()
	select {
	case err := <-done:
		// The queue reports the cancellation itself when it arrives before it started.
		if err != nil && !errors.Is(err, context.Canceled) {
			t.Fatalf("Run() = %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run() did not return once cancelled")
	}
}

func TestSetupAPIServesTheRunMetricsAndStops(t *testing.T) {
	t.Setenv("TEST_METRICS_ADDR", "127.0.0.1:0")
	url := storetest.NewPool(t).Config().ConnString()
	var logs bytes.Buffer
	rt := service.Runtime{
		Mode: "api", EnvPrefix: "TEST_", DatabaseURL: url, ShutdownTimeout: time.Second,
		Logger: slog.New(slog.NewTextHandler(&logs, nil)), GRPC: grpc.NewServer(),
	}

	proc, err := Setup(context.Background(), rt)
	if err != nil {
		t.Fatalf("Setup() = %v", err)
	}
	defer proc.Close()
	addr := regexp.MustCompile(`metrics_addr=(\S+)`).FindStringSubmatch(logs.String())
	if addr == nil {
		t.Fatalf("startup log %q does not show the metrics address", logs.String())
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- proc.Run(ctx) }()
	body := scrape(t, "http://"+addr[1]+"/metrics")
	for _, want := range []string{`area_runs_total{status="failed"} 0`, `area_runs_total{status="succeeded"} 0`, `area_run_duration_seconds_count{status="failed"} 0`} {
		if !strings.Contains(body, want) {
			t.Errorf("/metrics misses %q:\n%s", want, body)
		}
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

// scrape reads url, retrying while the server starts.
func scrape(t *testing.T, url string) string {
	t.Helper()
	client := &http.Client{Timeout: time.Second}
	for range 50 {
		req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, http.NoBody)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := client.Do(req)
		if err == nil {
			body, readErr := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			if readErr != nil {
				t.Fatal(readErr)
			}
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("GET %s = %d", url, resp.StatusCode)
			}
			return string(body)
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("GET %s never answered", url)
	return ""
}

func TestSetupSchedulerRunsUntilCancelled(t *testing.T) {
	url := storetest.NewPool(t).Config().ConnString()
	var logs bytes.Buffer
	rt := service.Runtime{Mode: "scheduler", EnvPrefix: "TEST_", DatabaseURL: url, Logger: slog.New(slog.NewTextHandler(&logs, nil))}

	proc, err := Setup(context.Background(), rt)
	if err != nil {
		t.Fatalf("Setup() = %v", err)
	}
	defer proc.Close()
	if !strings.Contains(logs.String(), "batch=100") {
		t.Fatalf("startup log %q does not show the batch", logs.String())
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- proc.Run(ctx) }()
	time.Sleep(100 * time.Millisecond)
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run() = %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run() did not return once cancelled")
	}
	if strings.Contains(logs.String(), "tick failed") {
		t.Fatalf("a tick failed: %s", logs.String())
	}

	if _, err := Setup(context.Background(), service.Runtime{Mode: "scheduler", EnvPrefix: "TEST_", Logger: slog.Default()}); err == nil {
		t.Fatal("Setup() without DATABASE_URL = nil, want an error")
	}
}

func TestSetupAPIRegistersEngineService(t *testing.T) {
	url := pgtest.NewPool(t).Config().ConnString()
	srv := grpc.NewServer()
	proc, err := Setup(context.Background(), service.Runtime{Mode: "api", EnvPrefix: "TEST_", DatabaseURL: url, Logger: slog.Default(), GRPC: srv})
	if err != nil {
		t.Fatalf("Setup() = %v", err)
	}
	defer proc.Close()
	if _, ok := srv.GetServiceInfo()["area.engine.v1.EngineService"]; !ok {
		t.Fatalf("EngineService not registered: %v", srv.GetServiceInfo())
	}

	if _, err := Setup(context.Background(), service.Runtime{Mode: "api", EnvPrefix: "TEST_", Logger: slog.Default(), GRPC: grpc.NewServer()}); err == nil {
		t.Fatal("Setup() without DATABASE_URL = nil, want an error")
	}
}
