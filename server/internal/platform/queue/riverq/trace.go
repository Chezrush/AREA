package riverq

import (
	"context"
	"encoding/json"
	"fmt"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

const tracerName = "github.com/Chezrush/AREA/server/internal/platform/queue/riverq"

// The W3C trace context travels in the metadata of a job, never in its args, which decide whether
// two jobs are the same.
var propagator = propagation.TraceContext{}

// traceMetadata is the metadata that carries the trace of ctx, nil when there is none.
func traceMetadata(ctx context.Context) ([]byte, error) {
	carrier := propagation.MapCarrier{}
	propagator.Inject(ctx, carrier)
	if len(carrier) == 0 {
		return nil, nil
	}
	b, err := json.Marshal(carrier)
	if err != nil {
		return nil, fmt.Errorf("trace metadata: %w", err)
	}
	return b, nil
}

// startJobSpan starts the span of one execution, child of the span that queued the job. Without a
// readable trace in the metadata it starts a new trace.
func startJobSpan(ctx context.Context, kind string, attempt int, metadata []byte) (context.Context, trace.Span) {
	var m map[string]any
	if json.Unmarshal(metadata, &m) == nil {
		carrier := propagation.MapCarrier{}
		for _, key := range propagator.Fields() {
			if v, ok := m[key].(string); ok {
				carrier.Set(key, v)
			}
		}
		ctx = propagator.Extract(ctx, carrier)
	}
	return otel.Tracer(tracerName).Start(ctx, kind, trace.WithSpanKind(trace.SpanKindConsumer),
		trace.WithAttributes(attribute.Int("job.attempt", attempt)))
}
