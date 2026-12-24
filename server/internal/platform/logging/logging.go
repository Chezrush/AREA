// Package logging configure les journaux structurés (log/slog) communs à tous les services.
//
// Les journaux sont écrits en JSON sur la sortie standard. Chaque ligne émise avec un contexte porte
// request_id, trace_id et span_id, ce qui relie une ligne de journal à sa requête et à sa trace.
// Quand OpenTelemetry est actif, les mêmes journaux partent aussi vers le collecteur (Loki).
//
// Règle du projet : ni mot de passe, ni jeton, ni secret ne passe dans un journal.
package logging

import (
	"context"
	"io"
	"log/slog"

	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/otel/trace"

	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

// New crée le logger d'un service. Si exportOTel est vrai, les journaux sont aussi envoyés au
// LoggerProvider OpenTelemetry global (configuré par le paquet telemetry).
func New(w io.Writer, service string, level slog.Level, exportOTel bool) *slog.Logger {
	var h slog.Handler = slog.NewJSONHandler(w, &slog.HandlerOptions{Level: level})
	h = contextHandler{Handler: h}
	if exportOTel {
		h = slog.NewMultiHandler(h, levelFilter{Handler: otelslog.NewHandler(service), level: level})
	}
	return slog.New(h).With(slog.String("service", service))
}

// contextHandler ajoute aux enregistrements les identifiants présents dans le contexte.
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

// levelFilter applique au pont OpenTelemetry le même niveau minimal qu'à la sortie standard.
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
