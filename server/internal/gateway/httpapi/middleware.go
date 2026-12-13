package httpapi

import (
	"log/slog"
	"mime"
	"net/http"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// statusRecorder retient le statut HTTP écrit, pour le journal d'accès et la récupération.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	if r.status == 0 {
		r.status = code
	}
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	return r.ResponseWriter.Write(b)
}

// Unwrap permet à http.ResponseController d'atteindre le ResponseWriter d'origine.
func (r *statusRecorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

// accessLog écrit une ligne par requête. GET /health, appelé en boucle par les healthchecks, est
// journalisé au niveau Debug.
func accessLog(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w}
		next.ServeHTTP(rec, r)
		level := slog.LevelInfo
		switch {
		case rec.status >= http.StatusInternalServerError && r.URL.Path != "/health":
			level = slog.LevelError
		case r.URL.Path == "/health":
			level = slog.LevelDebug
		}
		logger.Log(r.Context(), level, "requête HTTP",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Int("status", rec.status),
			slog.Float64("duration_ms", float64(time.Since(start).Microseconds())/1000),
		)
	})
}

// recovery transforme un panic en réponse 500 problem+json, sans divulguer son contenu au client.
func recovery(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &statusRecorder{ResponseWriter: w}
		defer recoverPanic(logger, rec, r)
		next.ServeHTTP(rec, r)
	})
}

func recoverPanic(logger *slog.Logger, rec *statusRecorder, r *http.Request) {
	v := recover()
	if v == nil {
		return
	}
	if v == http.ErrAbortHandler { //nolint:errorlint // valeur sentinelle comparée telle quelle par net/http
		panic(v)
	}
	logger.ErrorContext(r.Context(), "panic dans une requête HTTP", slog.Any("panic", v))
	if rec.status == 0 {
		apperr.WriteProblem(rec, r, apperr.New(apperr.ServerInternal, ""))
	}
}

// securityHeaders pose les en-têtes de sécurité communs à toutes les réponses.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

// requireJSON refuses a request body that is not declared as JSON. A form of
// another site can send one without the preflight that would stop it, and a
// login forged that way would leave the browser with the attacker's session.
func requireJSON(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hasBody := (r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodPatch) && r.ContentLength != 0
		if media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); hasBody && (err != nil || media != "application/json") {
			apperr.WriteProblem(w, r, apperr.New(apperr.RequestInvalid, "The request body must be application/json."))
			return
		}
		next.ServeHTTP(w, r)
	})
}

// routeName nomme la trace HTTP d'après la route (« GET /health ») plutôt que d'après le chemin
// brut, pour que Grafana regroupe les requêtes par endpoint. Le routeur renseigne r.Pattern sur la
// requête qu'il reçoit : ce middleware doit donc l'envelopper directement.
func routeName(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		if r.Pattern != "" {
			span := trace.SpanFromContext(r.Context())
			span.SetName(r.Pattern)
			span.SetAttributes(attribute.String("http.route", r.Pattern))
		}
	})
}
