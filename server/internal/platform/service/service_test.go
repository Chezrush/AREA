package service

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/Chezrush/AREA/server/internal/platform/grpcx"
)

func TestInstanceName(t *testing.T) {
	single := Spec{Name: "identity"}
	multi := Spec{Name: "engine", Modes: []string{"api", "worker"}}

	tests := []struct {
		name    string
		spec    Spec
		mode    string
		want    string
		wantErr bool
	}{
		{name: "single mode", spec: single, want: "identity"},
		{name: "unknown command", spec: single, mode: "serve", wantErr: true},
		{name: "known mode", spec: multi, mode: "worker", want: "engine-worker"},
		{name: "missing mode", spec: multi, wantErr: true},
		{name: "unknown mode", spec: multi, mode: "cron", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := instanceName(tt.spec, tt.mode)
			if (err != nil) != tt.wantErr || got != tt.want {
				t.Fatalf("instanceName() = %q, %v; want %q, error %t", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestServeIsHealthyUntilStopped(t *testing.T) {
	lis, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := lis.Addr().String()
	if err := lis.Close(); err != nil {
		t.Fatal(err)
	}

	stop := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- serve(stop, "test", Spec{Name: "test"}, Config{GRPCAddr: addr, ShutdownTimeout: time.Second})
	}()

	deadline := time.Now().Add(5 * time.Second)
	for {
		err = grpcx.Probe(context.Background(), addr, time.Second)
		if err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("service never became healthy: %v", err)
		}
		time.Sleep(20 * time.Millisecond)
	}

	close(stop)
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("serve() = %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("serve() did not return once stopped")
	}
}

// A stop that arrives before Serve is reached must not turn into a failure. The two goroutines
// race, so the case is repeated.
func TestServeStoppedDuringStartUp(t *testing.T) {
	stop := make(chan struct{})
	close(stop)
	for range 100 {
		err := serve(stop, "test", Spec{Name: "test"}, Config{GRPCAddr: "127.0.0.1:0", ShutdownTimeout: time.Second})
		if err != nil {
			t.Fatalf("serve() = %v", err)
		}
	}
}

func TestServeStopsCleanlyWithoutCollector(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://127.0.0.1:1")
	stop := make(chan struct{})
	close(stop)
	err := serve(stop, "test", Spec{Name: "test"}, Config{GRPCAddr: "127.0.0.1:0", ShutdownTimeout: time.Second})
	if err != nil {
		t.Fatalf("serve() = %v", err)
	}
}
