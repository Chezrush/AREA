// Package logging sets up the structured logs (log/slog) shared by every service.
//
// Logs are written as JSON on standard output. Every line emitted with a context carries request_id,
// trace_id and span_id, which tie a log line to its request and to its trace. When OpenTelemetry is
// on, the same logs also go to the collector (Loki).
//
// Project rule: no password, token or secret ever goes into a log.
package logging

import (
	"context"
	"io"
	"log/slog"

	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/otel/trace"

	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

// New returns the logger of a service. When exportOTel is true, the logs are also sent to the global
// OpenTelemetry LoggerProvider (set up by the telemetry package).
func New(w io.Writer, service string, level slog.Level, exportOTel bool) *slog.Logger {
	var h slog.Handler = slog.NewJSONHandler(w, &slog.HandlerOptions{Level: level})
	h = contextHandler{Handler: h}
	if exportOTel {
		h = slog.NewMultiHandler(h, levelFilter{Handler: otelslog.NewHandler(service), level: level})
	}
	return slog.New(h).With(slog.String("service", service))
}

// contextHandler adds to the records the identifiers found in the context.
type contextHandler struct{ slog.Handler }

func (h contextHandler) Handle(ctx context.Context, r slog.Record) error {
	if id := requestid.FromContext(ctx); id != "" {
		r.AddAttrs(slog.String("request_id", id))
	}
	if sc := trace.SpanContextFromContext(ctx); sc.IsValid() {
		// A line about something recorded earlier names its own trace: it is not written twice.
		if !hasAttr(r, "trace_id") {
			r.AddAttrs(slog.String("trace_id", sc.TraceID().String()))
		}
		r.AddAttrs(slog.String("span_id", sc.SpanID().String()))
	}
	return h.Handler.Handle(ctx, r)
}

func hasAttr(r slog.Record, key string) bool {
	found := false
	r.Attrs(func(a slog.Attr) bool {
		found = a.Key == key
		return !found
	})
	return found
}

func (h contextHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return contextHandler{Handler: h.Handler.WithAttrs(attrs)}
}

func (h contextHandler) WithGroup(name string) slog.Handler {
	return contextHandler{Handler: h.Handler.WithGroup(name)}
}

// levelFilter gives the OpenTelemetry bridge the same minimum level as standard output.
type levelFilter struct {
	slog.Handler
	level slog.Level
}

func (h levelFilter) Enabled(ctx context.Context, l slog.Level) bool {
	return l >= h.level && h.Handler.Enabled(ctx, l)
}

func (h levelFilter) WithAttrs(attrs []slog.Attr) slog.Handler {
	return levelFilter{Handler: h.Handler.WithAttrs(attrs), level: h.level}
}

func (h levelFilter) WithGroup(name string) slog.Handler {
	return levelFilter{Handler: h.Handler.WithGroup(name), level: h.level}
}
