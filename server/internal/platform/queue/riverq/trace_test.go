package riverq

import (
	"context"
	"testing"
	"time"

	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"

	"github.com/Chezrush/AREA/server/internal/platform/queue"
)

func useTracer(t *testing.T) {
	t.Helper()
	previous := otel.GetTracerProvider()
	tp := sdktrace.NewTracerProvider()
	otel.SetTracerProvider(tp)
	t.Cleanup(func() {
		otel.SetTracerProvider(previous)
		_ = tp.Shutdown(context.Background())
	})
}

// A job queued by a job continues the trace of the first enqueue, and the trace is not part of
// what makes two jobs the same.
func TestJobsContinueTheTraceOfTheirEnqueue(t *testing.T) {
	useTracer(t)
	pool := newPool(t)
	producer := newQueue(t, pool, nil)
	seen := make(chan trace.SpanContext, 2)
	q := newQueue(t, pool, func(ctx context.Context, j *queue.Job[testArgs]) error {
		seen <- trace.SpanContextFromContext(ctx)
		if j.Args.N != 1 {
			return nil
		}
		tx, err := pool.Begin(ctx)
		if err != nil {
			return err
		}
		if err := producer.EnqueueTx(ctx, tx, testArgs{N: 2}, queue.InsertOpts{}); err != nil {
			return err
		}
		return tx.Commit(ctx)
	})

	ctx, span := otel.Tracer("test").Start(context.Background(), "caller")
	defer span.End()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []context.Context{ctx, context.Background()} {
		if err := producer.EnqueueTx(c, tx, testArgs{N: 1}, queue.InsertOpts{Unique: true}); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if n := countJobs(t, pool); n != 1 {
		t.Fatalf("same args in two traces: %d jobs, want 1", n)
	}

	run(t, q, 5*time.Second)
	want := span.SpanContext()
	for i := range 2 {
		select {
		case got := <-seen:
			if got.TraceID() != want.TraceID() || got.SpanID() == want.SpanID() {
				t.Fatalf("job %d: span %s of trace %s, want a new span of trace %s", i+1, got.SpanID(), got.TraceID(), want.TraceID())
			}
		case <-time.After(15 * time.Second):
			t.Fatal("job not worked")
		}
	}
}

func TestJobWithoutReadableTraceStartsOne(t *testing.T) {
	useTracer(t)
	for name, metadata := range map[string]string{
		"none":        "",
		"not JSON":    "{",
		"no trace":    `{"other":1}`,
		"wrong type":  `{"traceparent":7}`,
		"wrong value": `{"traceparent":"nope"}`,
	} {
		ctx, span := startJobSpan(context.Background(), "test", 1, []byte(metadata))
		if !trace.SpanContextFromContext(ctx).IsValid() {
			t.Errorf("%s: no trace started", name)
		}
		span.End()
	}
	if m, err := traceMetadata(context.Background()); err != nil || m != nil {
		t.Errorf("traceMetadata(no span) = %s, %v, want nil", m, err)
	}
}
