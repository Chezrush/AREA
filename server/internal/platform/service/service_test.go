package service

import (
	"context"
	"encoding/base64"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/Chezrush/AREA/server/internal/platform/crypto"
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
		done <- serve(stop, "test", "", Spec{Name: "test"}, testConfig(Config{GRPCAddr: addr, ShutdownTimeout: time.Second}))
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
		err := serve(stop, "test", "", Spec{Name: "test"}, testConfig(Config{GRPCAddr: "127.0.0.1:0", ShutdownTimeout: time.Second}))
		if err != nil {
			t.Fatalf("serve() = %v", err)
		}
	}
}

func TestServeStopsCleanlyWithoutCollector(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://127.0.0.1:1")
	stop := make(chan struct{})
	close(stop)
	err := serve(stop, "test", "", Spec{Name: "test"}, testConfig(Config{GRPCAddr: "127.0.0.1:0", ShutdownTimeout: time.Second}))
	if err != nil {
		t.Fatalf("serve() = %v", err)
	}
}

func TestServeRunsProcessUntilStopped(t *testing.T) {
	stop := make(chan struct{})
	started := make(chan struct{})
	var gotMode string
	closed := false
	spec := Spec{Name: "test", Setup: func(_ context.Context, rt Runtime) (Process, error) {
		gotMode = rt.Mode
		return Process{
			Run: func(ctx context.Context) error {
				close(started)
				<-ctx.Done()
				return nil
			},
			Close: func() { closed = true },
		}, nil
	}}
	done := make(chan error, 1)
	go func() {
		done <- serve(stop, "test-worker", "worker", spec, testConfig(Config{GRPCAddr: "127.0.0.1:0", ShutdownTimeout: time.Second}))
	}()

	<-started
	close(stop)
	if err := <-done; err != nil {
		t.Fatalf("serve() = %v", err)
	}
	if gotMode != "worker" || !closed {
		t.Fatalf("mode %q, closed %t", gotMode, closed)
	}
}

func TestServeStopsWhenProcessEnds(t *testing.T) {
	boom := errors.New("boom")
	spec := Spec{Name: "test", Setup: func(context.Context, Runtime) (Process, error) {
		return Process{Run: func(context.Context) error { return boom }}, nil
	}}
	err := serve(make(chan struct{}), "test", "", spec, testConfig(Config{GRPCAddr: "127.0.0.1:0", ShutdownTimeout: time.Second}))
	if !errors.Is(err, boom) {
		t.Fatalf("serve() = %v, want %v", err, boom)
	}

	spec.Setup = func(context.Context, Runtime) (Process, error) {
		return Process{Run: func(context.Context) error { return nil }}, nil
	}
	if err := serve(make(chan struct{}), "test", "", spec, testConfig(Config{GRPCAddr: "127.0.0.1:0", ShutdownTimeout: time.Second})); err == nil {
		t.Fatal("serve() = nil, want an error when the process ends on its own")
	}
}

func TestServeReturnsSetupError(t *testing.T) {
	boom := errors.New("boom")
	spec := Spec{Name: "test", Setup: func(context.Context, Runtime) (Process, error) { return Process{}, boom }}
	if err := serve(make(chan struct{}), "test", "", spec, testConfig(Config{GRPCAddr: "127.0.0.1:0"})); !errors.Is(err, boom) {
		t.Fatalf("serve() = %v, want %v", err, boom)
	}
}

// testConfig adds to cfg what every service needs to start.
func testConfig(cfg Config) Config {
	cfg.GatewayPublicKey = base64.StdEncoding.EncodeToString(make([]byte, crypto.PublicKeySize))
	cfg.Environment = "development"
	return cfg
}

func TestServeRefusesToStartWithoutThePublicKeyOfGateway(t *testing.T) {
	err := serve(make(chan struct{}), "test", "", Spec{Name: "test", EnvPrefix: "TEST_"}, Config{GRPCAddr: "127.0.0.1:0"})
	if err == nil || !strings.Contains(err.Error(), "TEST_GATEWAY_PUBLIC_KEY") {
		t.Fatalf("serve() = %v, want it to name the variable", err)
	}
}
