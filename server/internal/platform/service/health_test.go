package service

import (
	"bytes"
	"context"
	"log/slog"
	"net"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"

	"github.com/Chezrush/AREA/server/internal/platform/grpcx"
	"github.com/Chezrush/AREA/server/internal/platform/pgtest"
)

func TestServeSaysWhetherItReachesItsDatabase(t *testing.T) {
	// Accepts connections and never answers, as a database that hangs.
	silent, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = silent.Close() })

	tests := []struct {
		name string
		url  string
		want healthpb.HealthCheckResponse_ServingStatus
	}{
		{name: "reachable", url: pgtest.NewURL(t), want: healthpb.HealthCheckResponse_SERVING},
		{name: "stopped", url: "postgres://engine@127.0.0.1:1/area?sslmode=disable", want: healthpb.HealthCheckResponse_NOT_SERVING},
		{name: "silent", url: "postgres://engine@" + silent.Addr().String() + "/area?sslmode=disable", want: healthpb.HealthCheckResponse_NOT_SERVING},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := startWithDatabase(t, tt.url)
			// Docker probes the empty name: the process stays healthy whatever its database does.
			defer func() {
				alive, err := client.Check(t.Context(), &healthpb.HealthCheckRequest{})
				if err != nil || alive.GetStatus() != healthpb.HealthCheckResponse_SERVING {
					t.Errorf("process = %v, %v; want SERVING", alive.GetStatus(), err)
				}
			}()
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			resp, err := client.Check(ctx, &healthpb.HealthCheckRequest{Service: grpcx.DatabaseHealthService})
			// A silent database may spend the whole deadline, which is a failure too.
			if tt.name == "silent" && status.Code(err) == codes.DeadlineExceeded {
				return
			}
			if err != nil || resp.GetStatus() != tt.want {
				t.Fatalf("database = %v, %v; want %v", resp.GetStatus(), err, tt.want)
			}
		})
	}
}

func TestServeWithoutDatabaseHasNoDatabaseCheck(t *testing.T) {
	client := startWithDatabase(t, "")
	_, err := client.Check(t.Context(), &healthpb.HealthCheckRequest{Service: grpcx.DatabaseHealthService})
	if status.Code(err) != codes.NotFound {
		t.Fatalf("Check() = %v, want NotFound", err)
	}
}

func TestDatabaseFailureDoesNotLogThePassword(t *testing.T) {
	pool, err := healthPool(t.Context(), "postgres://engine:s3cr3t-password@127.0.0.1:1/area?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	var logs bytes.Buffer
	checks := healthServer{Server: health.NewServer(), database: pool, logger: slog.New(slog.NewJSONHandler(&logs, nil))}

	resp, err := checks.Check(t.Context(), &healthpb.HealthCheckRequest{Service: grpcx.DatabaseHealthService})
	if err != nil || resp.GetStatus() != healthpb.HealthCheckResponse_NOT_SERVING {
		t.Fatalf("Check() = %v, %v", resp.GetStatus(), err)
	}
	if !strings.Contains(logs.String(), "database unreachable") || strings.Contains(logs.String(), "s3cr3t-password") {
		t.Fatalf("logs = %s", logs.String())
	}
}

func TestAbandonedDatabasePingIsNotAnOutage(t *testing.T) {
	pool, err := healthPool(t.Context(), "postgres://engine@127.0.0.1:1/area?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	var logs bytes.Buffer
	checks := healthServer{Server: health.NewServer(), database: pool, logger: slog.New(slog.NewJSONHandler(&logs, nil))}
	gone, cancel := context.WithCancel(t.Context())
	cancel()

	resp, err := checks.Check(gone, &healthpb.HealthCheckRequest{Service: grpcx.DatabaseHealthService})
	if err != nil || resp.GetStatus() != healthpb.HealthCheckResponse_NOT_SERVING {
		t.Fatalf("Check() = %v, %v", resp.GetStatus(), err)
	}
	if logs.Len() != 0 {
		t.Fatalf("logs = %s", logs.String())
	}
}

// startWithDatabase runs a service on a database URL until the test ends.
func startWithDatabase(t *testing.T, url string) healthpb.HealthClient {
	t.Helper()
	lis, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := lis.Addr().String()
	if err := lis.Close(); err != nil {
		t.Fatal(err)
	}
	stop, done := make(chan struct{}), make(chan error, 1)
	go func() {
		done <- serve(stop, "test", "", Spec{Name: "test"}, testConfig(Config{GRPCAddr: addr, DatabaseURL: url, ShutdownTimeout: time.Second}))
	}()
	t.Cleanup(func() {
		close(stop)
		if err := <-done; err != nil {
			t.Errorf("serve() = %v", err)
		}
	})

	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		err := grpcx.Probe(context.Background(), addr, time.Second)
		if err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("service never became healthy: %v", err)
		}
	}
	conn, err := grpcx.NewClient(addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return healthpb.NewHealthClient(conn)
}
