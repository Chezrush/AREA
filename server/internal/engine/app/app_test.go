package app

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc"

	"github.com/Chezrush/AREA/server/internal/engine/store/storetest"
	"github.com/Chezrush/AREA/server/internal/platform/pgtest"
	"github.com/Chezrush/AREA/server/internal/platform/service"
)

func TestConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     Config
		wantErr bool
	}{
		{name: "defaults", cfg: Config{WorkerConcurrency: 10, JobMaxAttempts: 5, PollInterval: time.Minute, SchedulerTick: 5 * time.Second, SchedulerBatch: 100, ConnectorTimeout: time.Second, PollConflictRetries: 3, WorkflowTimeout: time.Second, StepMaxAttempts: 3, StepRetryDelay: time.Second, StepRetryFactor: 2, StepRetryMaxDelay: time.Minute}},
		{name: "one worker", cfg: Config{WorkerConcurrency: 1, JobMaxAttempts: 1, PollInterval: time.Second, SchedulerTick: 100 * time.Millisecond, SchedulerBatch: 1, ConnectorTimeout: time.Second, PollConflictRetries: 3, WorkflowTimeout: time.Second, StepMaxAttempts: 3, StepRetryDelay: time.Second, StepRetryFactor: 2, StepRetryMaxDelay: time.Minute}},
		{name: "zero concurrency", cfg: Config{WorkerConcurrency: 0, JobMaxAttempts: 5, PollInterval: time.Minute, SchedulerTick: 5 * time.Second, SchedulerBatch: 100, ConnectorTimeout: time.Second, PollConflictRetries: 3, WorkflowTimeout: time.Second, StepMaxAttempts: 3, StepRetryDelay: time.Second, StepRetryFactor: 2, StepRetryMaxDelay: time.Minute}, wantErr: true},
		{name: "negative concurrency", cfg: Config{WorkerConcurrency: -1, JobMaxAttempts: 5, PollInterval: time.Minute, SchedulerTick: 5 * time.Second, SchedulerBatch: 100, ConnectorTimeout: time.Second, PollConflictRetries: 3, WorkflowTimeout: time.Second, StepMaxAttempts: 3, StepRetryDelay: time.Second, StepRetryFactor: 2, StepRetryMaxDelay: time.Minute}, wantErr: true},
		{name: "zero attempts", cfg: Config{WorkerConcurrency: 10, JobMaxAttempts: 0, PollInterval: time.Minute, SchedulerTick: 5 * time.Second, SchedulerBatch: 100, ConnectorTimeout: time.Second, PollConflictRetries: 3, WorkflowTimeout: time.Second, StepMaxAttempts: 3, StepRetryDelay: time.Second, StepRetryFactor: 2, StepRetryMaxDelay: time.Minute}, wantErr: true},
		{name: "tick under 100ms", cfg: Config{WorkerConcurrency: 10, JobMaxAttempts: 5, PollInterval: time.Minute, SchedulerTick: 10 * time.Millisecond, SchedulerBatch: 100, ConnectorTimeout: time.Second, PollConflictRetries: 3, WorkflowTimeout: time.Second, StepMaxAttempts: 3, StepRetryDelay: time.Second, StepRetryFactor: 2, StepRetryMaxDelay: time.Minute}, wantErr: true},
		{name: "zero batch", cfg: Config{WorkerConcurrency: 10, JobMaxAttempts: 5, PollInterval: time.Minute, SchedulerTick: 5 * time.Second, SchedulerBatch: 0, ConnectorTimeout: time.Second, PollConflictRetries: 3, WorkflowTimeout: time.Second, StepMaxAttempts: 3, StepRetryDelay: time.Second, StepRetryFactor: 2, StepRetryMaxDelay: time.Minute}, wantErr: true},
		{name: "batch too large", cfg: Config{WorkerConcurrency: 10, JobMaxAttempts: 5, PollInterval: time.Minute, SchedulerTick: 5 * time.Second, SchedulerBatch: 10001, ConnectorTimeout: time.Second, PollConflictRetries: 3, WorkflowTimeout: time.Second, StepMaxAttempts: 3, StepRetryDelay: time.Second, StepRetryFactor: 2, StepRetryMaxDelay: time.Minute}, wantErr: true},
		{name: "no connector timeout", cfg: Config{WorkerConcurrency: 10, JobMaxAttempts: 5, PollInterval: time.Minute, SchedulerTick: 5 * time.Second, SchedulerBatch: 100, PollConflictRetries: 3, WorkflowTimeout: time.Second, StepMaxAttempts: 3, StepRetryDelay: time.Second, StepRetryFactor: 2, StepRetryMaxDelay: time.Minute}, wantErr: true},
		{name: "no workflow timeout", cfg: Config{WorkerConcurrency: 10, JobMaxAttempts: 5, PollInterval: time.Minute, SchedulerTick: 5 * time.Second, SchedulerBatch: 100, ConnectorTimeout: time.Second, PollConflictRetries: 3, StepMaxAttempts: 3, StepRetryDelay: time.Second, StepRetryFactor: 2, StepRetryMaxDelay: time.Minute}, wantErr: true},
		{name: "no conflict retry", cfg: Config{WorkerConcurrency: 10, JobMaxAttempts: 5, PollInterval: time.Minute, SchedulerTick: 5 * time.Second, SchedulerBatch: 100, ConnectorTimeout: time.Second, WorkflowTimeout: time.Second, StepMaxAttempts: 3, StepRetryDelay: time.Second, StepRetryFactor: 2, StepRetryMaxDelay: time.Minute}, wantErr: true},
		{name: "too many conflict retries", cfg: Config{WorkerConcurrency: 10, JobMaxAttempts: 5, PollInterval: time.Minute, SchedulerTick: 5 * time.Second, SchedulerBatch: 100, ConnectorTimeout: time.Second, PollConflictRetries: 11, WorkflowTimeout: time.Second, StepMaxAttempts: 3, StepRetryDelay: time.Second, StepRetryFactor: 2, StepRetryMaxDelay: time.Minute}, wantErr: true},
		{name: "zero step attempts", cfg: Config{WorkerConcurrency: 10, JobMaxAttempts: 5, PollInterval: time.Minute, SchedulerTick: 5 * time.Second, SchedulerBatch: 100, ConnectorTimeout: time.Second, PollConflictRetries: 3, WorkflowTimeout: time.Second, StepMaxAttempts: 0, StepRetryDelay: time.Second, StepRetryFactor: 2, StepRetryMaxDelay: time.Minute}, wantErr: true},
		{name: "too many step attempts", cfg: Config{WorkerConcurrency: 10, JobMaxAttempts: 5, PollInterval: time.Minute, SchedulerTick: 5 * time.Second, SchedulerBatch: 100, ConnectorTimeout: time.Second, PollConflictRetries: 3, WorkflowTimeout: time.Second, StepMaxAttempts: 21, StepRetryDelay: time.Second, StepRetryFactor: 2, StepRetryMaxDelay: time.Minute}, wantErr: true},
		{name: "no retry delay", cfg: Config{WorkerConcurrency: 10, JobMaxAttempts: 5, PollInterval: time.Minute, SchedulerTick: 5 * time.Second, SchedulerBatch: 100, ConnectorTimeout: time.Second, PollConflictRetries: 3, WorkflowTimeout: time.Second, StepMaxAttempts: 3, StepRetryFactor: 2, StepRetryMaxDelay: time.Minute}, wantErr: true},
		{name: "max delay under delay", cfg: Config{WorkerConcurrency: 10, JobMaxAttempts: 5, PollInterval: time.Minute, SchedulerTick: 5 * time.Second, SchedulerBatch: 100, ConnectorTimeout: time.Second, PollConflictRetries: 3, WorkflowTimeout: time.Second, StepMaxAttempts: 3, StepRetryDelay: time.Minute, StepRetryFactor: 2, StepRetryMaxDelay: time.Second}, wantErr: true},
		{name: "shrinking delays", cfg: Config{WorkerConcurrency: 10, JobMaxAttempts: 5, PollInterval: time.Minute, SchedulerTick: 5 * time.Second, SchedulerBatch: 100, ConnectorTimeout: time.Second, PollConflictRetries: 3, WorkflowTimeout: time.Second, StepMaxAttempts: 3, StepRetryDelay: time.Second, StepRetryFactor: 0.5, StepRetryMaxDelay: time.Minute}, wantErr: true},
		{name: "poll interval under 1s", cfg: Config{WorkerConcurrency: 10, JobMaxAttempts: 5, PollInterval: 500 * time.Millisecond, SchedulerTick: 5 * time.Second, SchedulerBatch: 100, ConnectorTimeout: time.Second, PollConflictRetries: 3, WorkflowTimeout: time.Second, StepMaxAttempts: 3, StepRetryDelay: time.Second, StepRetryFactor: 2, StepRetryMaxDelay: time.Minute}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.cfg.Validate(); (err != nil) != tt.wantErr {
				t.Fatalf("Validate() = %v, want error %t", err, tt.wantErr)
			}
		})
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
	url := storetest.NewPool(t).Config().ConnString()
	var logs bytes.Buffer
	rt := service.Runtime{Mode: "worker", EnvPrefix: "TEST_", DatabaseURL: url, ShutdownTimeout: time.Second, Logger: slog.New(slog.NewTextHandler(&logs, nil))}

	proc, err := Setup(context.Background(), rt)
	if err != nil {
		t.Fatalf("Setup() = %v", err)
	}
	defer proc.Close()
	if !strings.Contains(logs.String(), "concurrency=7") || !strings.Contains(logs.String(), "job_kinds=2") {
		t.Fatalf("startup log %q does not show the concurrency", logs.String())
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- proc.Run(ctx) }()
	time.Sleep(200 * time.Millisecond)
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
