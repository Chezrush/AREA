package app

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc"

	"github.com/Chezrush/AREA/server/internal/platform/pgtest"
	"github.com/Chezrush/AREA/server/internal/platform/service"
)

func TestConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     Config
		wantErr bool
	}{
		{name: "defaults", cfg: Config{WorkerConcurrency: 10, JobMaxAttempts: 5, PollInterval: time.Minute}},
		{name: "one worker", cfg: Config{WorkerConcurrency: 1, JobMaxAttempts: 1, PollInterval: time.Second}},
		{name: "zero concurrency", cfg: Config{WorkerConcurrency: 0, JobMaxAttempts: 5, PollInterval: time.Minute}, wantErr: true},
		{name: "negative concurrency", cfg: Config{WorkerConcurrency: -1, JobMaxAttempts: 5, PollInterval: time.Minute}, wantErr: true},
		{name: "zero attempts", cfg: Config{WorkerConcurrency: 10, JobMaxAttempts: 0, PollInterval: time.Minute}, wantErr: true},
		{name: "poll interval under 1s", cfg: Config{WorkerConcurrency: 10, JobMaxAttempts: 5, PollInterval: 500 * time.Millisecond}, wantErr: true},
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
	url := pgtest.NewPool(t).Config().ConnString()
	var logs bytes.Buffer
	rt := service.Runtime{Mode: "worker", EnvPrefix: "TEST_", DatabaseURL: url, ShutdownTimeout: time.Second, Logger: slog.New(slog.NewTextHandler(&logs, nil))}

	proc, err := Setup(context.Background(), rt)
	if err != nil {
		t.Fatalf("Setup() = %v", err)
	}
	defer proc.Close()
	if !strings.Contains(logs.String(), "concurrency=7") {
		t.Fatalf("startup log %q does not show the concurrency", logs.String())
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- proc.Run(ctx) }()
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

func TestSetupSchedulerHasNoProcessYet(t *testing.T) {
	proc, err := Setup(context.Background(), service.Runtime{Mode: "scheduler", EnvPrefix: "TEST_", Logger: slog.Default()})
	if err != nil || proc.Run != nil {
		t.Fatalf("Setup() = %+v, %v", proc, err)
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
