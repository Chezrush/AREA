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

// statusRecorder keeps the HTTP status that was written, for the access log and the recovery.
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

// Unwrap lets http.ResponseController reach the original ResponseWriter.
func (r *statusRecorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

// accessLog writes one line per request. GET /health, which the healthchecks call in a loop, is
// logged at the Debug level.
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
		logger.Log(r.Context(), level, "HTTP request",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Int("status", rec.status),
			slog.Float64("duration_ms", float64(time.Since(start).Microseconds())/1000),
		)
	})
}

// recovery turns a panic into a 500 problem+json response, without showing its content to the client.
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
	if v == http.ErrAbortHandler { //nolint:errorlint // sentinel value that net/http compares as it is
		panic(v) //nolint:forbidigo // net/http expects this sentinel to keep unwinding
	}
	logger.ErrorContext(r.Context(), "panic in an HTTP request", slog.Any("panic", v))
	if rec.status == 0 {
		apperr.WriteProblem(rec, r, apperr.New(apperr.ServerInternal, ""))
	}
}

// securityHeaders sets the security headers shared by every response.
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

// routeName names the HTTP trace after the route ("GET /health") rather than the raw path, so that
// Grafana groups requests by endpoint. The router sets r.Pattern on the request it receives: this
// middleware must therefore wrap it directly.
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
