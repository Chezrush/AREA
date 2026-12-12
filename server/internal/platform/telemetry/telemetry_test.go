package telemetry

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"go.opentelemetry.io/otel"
)

func TestShutdownFlushesPendingTraces(t *testing.T) {
	var mu sync.Mutex
	received := map[string]bool{}
	collector := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		received[r.URL.Path] = true
	}))
	defer collector.Close()
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", collector.URL)

	shutdown, err := Setup(context.Background(), "test", "dev")
	if err != nil {
		t.Fatal(err)
	}
	_, span := otel.Tracer("test").Start(context.Background(), "pending")
	span.End()
	if err := shutdown(); err != nil {
		t.Fatalf("shutdown() = %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if !received["/v1/traces"] {
		t.Fatalf("trace not flushed, collector received %v", received)
	}
}

// The stop signal cancels the context of the process: the final export must still happen.
func TestShutdownFlushesAfterTheSetupContextIsCancelled(t *testing.T) {
	var mu sync.Mutex
	flushed := false
	collector := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		flushed = flushed || r.URL.Path == "/v1/traces"
	}))
	defer collector.Close()
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", collector.URL)

	ctx, cancel := context.WithCancel(context.Background())
	shutdown, err := Setup(ctx, "test", "dev")
	if err != nil {
		t.Fatal(err)
	}
	_, span := otel.Tracer("test").Start(context.Background(), "pending")
	span.End()
	cancel()
	if err := shutdown(); err != nil {
		t.Fatalf("shutdown() = %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if !flushed {
		t.Fatal("trace not flushed once the setup context was cancelled")
	}
}
