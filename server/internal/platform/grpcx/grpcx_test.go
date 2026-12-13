package grpcx_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"

	"github.com/Chezrush/AREA/server/internal/platform/grpcx"
	"github.com/Chezrush/AREA/server/internal/platform/logging"
	"github.com/Chezrush/AREA/server/internal/platform/requestid"
	"github.com/Chezrush/AREA/server/internal/platform/telemetry"
)

type logBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *logBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *logBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// serve starts a server of the package with its health service and returns its address.
func serve(t *testing.T, logger *slog.Logger, serving healthpb.HealthCheckResponse_ServingStatus, opts ...grpc.ServerOption) string {
	t.Helper()
	srv := grpcx.NewServer(logger, opts...)
	healthSrv := health.NewServer()
	healthSrv.SetServingStatus("", serving)
	healthpb.RegisterHealthServer(srv, healthSrv)
	lis, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)
	return lis.Addr().String()
}

func dial(t *testing.T, addr string) healthpb.HealthClient {
	t.Helper()
	conn, err := grpcx.NewClient(addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return healthpb.NewHealthClient(conn)
}

// The default Compose stack has no collector: the fields must be there anyway.
func TestCallLogCarriesTheMandatoryFieldsWithoutACollector(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
	shutdown, err := telemetry.Setup(t.Context(), "test", "dev")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = shutdown() })

	var out logBuffer
	logger := logging.New(&out, "identity", slog.LevelDebug, telemetry.Enabled())
	client := dial(t, serve(t, logger, healthpb.HealthCheckResponse_SERVING))
	if _, err := client.Check(requestid.WithID(t.Context(), "req-1"), &healthpb.HealthCheckRequest{}); err != nil {
		t.Fatal(err)
	}

	var line map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(out.String())), &line); err != nil {
		t.Fatalf("log %q: %v", out.String(), err)
	}
	if line["service"] != "identity" || line["request_id"] != "req-1" {
		t.Errorf("service %v, request_id %v", line["service"], line["request_id"])
	}
	for field, pattern := range map[string]string{"trace_id": "^[0-9a-f]{32}$", "span_id": "^[0-9a-f]{16}$"} {
		if value, _ := line[field].(string); !regexp.MustCompile(pattern).MatchString(value) {
			t.Errorf("%s = %q, want %s", field, value, pattern)
		}
	}
}

func TestPanicBecomesInternalWithoutItsContent(t *testing.T) {
	var out logBuffer
	logger := logging.New(&out, "test", slog.LevelInfo, false)
	addr := serve(t, logger, healthpb.HealthCheckResponse_SERVING,
		grpc.ChainUnaryInterceptor(func(context.Context, any, *grpc.UnaryServerInfo, grpc.UnaryHandler) (any, error) {
			panic("secret panic")
		}),
		grpc.ChainStreamInterceptor(func(any, grpc.ServerStream, *grpc.StreamServerInfo, grpc.StreamHandler) error {
			panic("secret panic")
		}),
	)
	client := dial(t, addr)

	_, unaryErr := client.Check(t.Context(), &healthpb.HealthCheckRequest{})
	stream, err := client.Watch(t.Context(), &healthpb.HealthCheckRequest{})
	if err != nil {
		t.Fatal(err)
	}
	_, streamErr := stream.Recv()

	for _, err := range []error{unaryErr, streamErr} {
		if status.Code(err) != codes.Internal || strings.Contains(err.Error(), "secret") {
			t.Errorf("error = %v, want Internal without the panic value", err)
		}
	}
}

func TestProbe(t *testing.T) {
	logger := slog.New(slog.DiscardHandler)
	if err := grpcx.Probe(t.Context(), serve(t, logger, healthpb.HealthCheckResponse_SERVING), time.Second); err != nil {
		t.Errorf("Probe() of a serving server = %v", err)
	}
	if err := grpcx.Probe(t.Context(), serve(t, logger, healthpb.HealthCheckResponse_NOT_SERVING), time.Second); err == nil {
		t.Error("Probe() of a server that is not serving = nil")
	}
}

func TestLocalAddr(t *testing.T) {
	for listen, want := range map[string]string{
		":50051":        "localhost:50051",
		"0.0.0.0:50051": "localhost:50051",
		"[::]:50051":    "localhost:50051",
		"engine:50051":  "engine:50051",
		"not an addr":   "not an addr",
	} {
		if got := grpcx.LocalAddr(listen); got != want {
			t.Errorf("LocalAddr(%q) = %q, want %q", listen, got, want)
		}
	}
}
