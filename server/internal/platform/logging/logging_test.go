package logging_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"testing"

	"go.opentelemetry.io/otel/trace"

	"github.com/Chezrush/AREA/server/internal/platform/logging"
	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

func decode(t *testing.T, out *bytes.Buffer) map[string]any {
	t.Helper()
	var line map[string]any
	if err := json.Unmarshal(out.Bytes(), &line); err != nil {
		t.Fatalf("log %q: %v", out, err)
	}
	return line
}

func TestLineCarriesTheMandatoryFields(t *testing.T) {
	ctx := trace.ContextWithSpanContext(requestid.WithID(t.Context(), "req-1"), trace.NewSpanContext(trace.SpanContextConfig{
		TraceID: trace.TraceID{0x0a},
		SpanID:  trace.SpanID{0x0b},
	}))
	for name, exportOTel := range map[string]bool{"stdout only": false, "with OpenTelemetry": true} {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			logger := logging.New(&out, "engine", slog.LevelInfo, exportOTel).With(slog.String("run_id", "r1"))
			logger.InfoContext(ctx, "step done")

			line := decode(t, &out)
			for field, want := range map[string]any{
				"msg": "step done", "level": "INFO", "service": "engine", "run_id": "r1", "request_id": "req-1",
				"trace_id": "0a000000000000000000000000000000", "span_id": "0b00000000000000",
			} {
				if line[field] != want {
					t.Errorf("%s = %v, want %v", field, line[field], want)
				}
			}
		})
	}
}

func TestAGivenTraceIsNotWrittenTwice(t *testing.T) {
	ctx := trace.ContextWithSpanContext(t.Context(), trace.NewSpanContext(trace.SpanContextConfig{
		TraceID: trace.TraceID{0x0a},
		SpanID:  trace.SpanID{0x0b},
	}))
	var out bytes.Buffer
	logging.New(&out, "engine", slog.LevelInfo, false).InfoContext(ctx, "run finished", slog.String("trace_id", "recorded"))
	if n := bytes.Count(out.Bytes(), []byte(`"trace_id"`)); n != 1 {
		t.Fatalf("trace_id written %d times: %s", n, &out)
	}
	if line := decode(t, &out); line["trace_id"] != "recorded" || line["span_id"] != "0b00000000000000" {
		t.Errorf("line = %v", line)
	}
}

func TestLineWithoutARequestHasNoEmptyField(t *testing.T) {
	var out bytes.Buffer
	logging.New(&out, "engine", slog.LevelInfo, false).InfoContext(t.Context(), "started")
	line := decode(t, &out)
	for _, field := range []string{"request_id", "trace_id", "span_id"} {
		if _, ok := line[field]; ok {
			t.Errorf("%s is set: %v", field, line[field])
		}
	}
}

func TestLevelFiltersTheLines(t *testing.T) {
	var out bytes.Buffer
	logger := logging.New(&out, "engine", slog.LevelWarn, true)
	logger.InfoContext(t.Context(), "quiet")
	if out.Len() != 0 {
		t.Fatalf("logged below the level: %s", &out)
	}
}
