package httpapi_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/Chezrush/AREA/server/internal/gateway/httpapi"
)

// The health probes must not count as traffic: they are neither traced nor measured.
func TestHealthProbesAreNotInstrumented(t *testing.T) {
	recorder := tracetest.NewSpanRecorder()
	previous := otel.GetTracerProvider()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder)))
	t.Cleanup(func() { otel.SetTracerProvider(previous) })

	server := httpapi.NewServer(fakeChecker{}, nil, time.Second, nil, time.Second, nil, time.Second, nil, time.Second, httpapi.OAuthSettings{}, noLimits())
	handler, err := httpapi.NewHandler(server, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/health", "/unknown"} {
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
	}
	if spans := recorder.Ended(); len(spans) != 1 {
		t.Fatalf("got %d spans, want only the one of /unknown", len(spans))
	}
}
