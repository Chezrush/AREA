// Package telemetry configure OpenTelemetry (traces, métriques, journaux) pour un service.
//
// L'export est activé seulement si OTEL_EXPORTER_OTLP_ENDPOINT est défini (par exemple
// http://lgtm:4318 avec le profil Compose « observability »). Les exportateurs lisent eux-mêmes les
// variables standard OTEL_* (point de collecte, en-têtes, délais). Sans point de collecte, les
// fournisseurs restent ceux par défaut d'OpenTelemetry, qui ne font rien : le service tourne
// normalement, sans rien exporter.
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
		return func() error { return nil }, nil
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
