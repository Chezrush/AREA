// Package telemetry sets up OpenTelemetry (traces, metrics, logs) for a service.
//
// Export is on only when OTEL_EXPORTER_OTLP_ENDPOINT is set (for example
// http://alloy:4318 with the Compose "observability" profile); the exporters read
// the standard OTEL_* variables themselves. Without it nothing is exported, but
// spans still get identifiers, so that every log line of a request carries
// trace_id and span_id (contract § 16).
package telemetry

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// flushTimeout bounds the final export. It counts apart from the shutdown timeout of a service, so
// that calls which used all of it do not leave the traces behind.
const flushTimeout = 5 * time.Second

// Shutdown flushes the export buffers and stops the providers, within flushTimeout.
type Shutdown func() error

// Enabled indique si un point de collecte OTLP est configuré.
func Enabled() bool {
	return os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT") != ""
}

// Setup installe les fournisseurs OpenTelemetry globaux du service.
func Setup(ctx context.Context, service, version string) (Shutdown, error) {
	// Le contexte de trace W3C est propagé dans tous les cas, pour ne pas casser une trace
	// commencée par un autre service.
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}))
	if !Enabled() {
		tp := sdktrace.NewTracerProvider()
		otel.SetTracerProvider(tp)
		return func() error { return tp.Shutdown(context.WithoutCancel(ctx)) }, nil
	}

	res, err := resource.New(ctx,
		resource.WithAttributes(
			attribute.String("service.name", service),
			attribute.String("service.version", version),
			attribute.String("service.namespace", "area"),
		),
		resource.WithFromEnv(),
		resource.WithTelemetrySDK(),
	)
	if err != nil {
		return nil, fmt.Errorf("ressource OpenTelemetry: %w", err)
	}

	traceExp, err := otlptracehttp.New(ctx)
	if err != nil {
		return nil, fmt.Errorf("export des traces: %w", err)
	}
	metricExp, err := otlpmetrichttp.New(ctx)
	if err != nil {
		return nil, fmt.Errorf("export des métriques: %w", err)
	}
	logExp, err := otlploghttp.New(ctx)
	if err != nil {
		return nil, fmt.Errorf("export des journaux: %w", err)
	}

	tp := sdktrace.NewTracerProvider(sdktrace.WithBatcher(traceExp), sdktrace.WithResource(res))
	mp := sdkmetric.NewMeterProvider(sdkmetric.WithReader(sdkmetric.NewPeriodicReader(metricExp)), sdkmetric.WithResource(res))
	lp := sdklog.NewLoggerProvider(sdklog.WithProcessor(sdklog.NewBatchProcessor(logExp)), sdklog.WithResource(res))

	otel.SetTracerProvider(tp)
	otel.SetMeterProvider(mp)
	otel.SetLoggerProvider(lp)

	return func() error {
		// Setup may be given a context that the stop signal cancels: the flush must not inherit that.
		flushCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), flushTimeout)
		defer cancel()
		return errors.Join(tp.Shutdown(flushCtx), mp.Shutdown(flushCtx), lp.Shutdown(flushCtx))
	}, nil
}
