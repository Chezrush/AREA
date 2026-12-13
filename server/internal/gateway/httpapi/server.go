package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	sentryhttp "github.com/getsentry/sentry-go/http"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"github.com/Chezrush/AREA/server/api"
	"github.com/Chezrush/AREA/server/internal/gateway/health"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

// HealthChecker donne l'état des services internes.
type HealthChecker interface {
	Check(ctx context.Context) health.Report
}

// Server implémente StrictServerInterface, l'interface générée depuis api/openapi.yaml : une
// opération ajoutée au contrat sans être implémentée ici empêche la compilation.
type Server struct {
	health          HealthChecker
	identity        Identity
	identityTimeout time.Duration
}

var _ StrictServerInterface = (*Server)(nil)

// NewServer crée l'implémentation de l'API. identityTimeout bounds each call to identity.
func NewServer(h HealthChecker, identity Identity, identityTimeout time.Duration) *Server {
	return &Server{health: h, identity: identity, identityTimeout: identityTimeout}
}

// GetHealth implémente GET /health.
func (s *Server) GetHealth(ctx context.Context, _ GetHealthRequestObject) (GetHealthResponseObject, error) {
	report := s.health.Check(ctx)
	body := HealthReport{Status: HealthStatusOk, Checks: make(map[string]HealthCheck, len(report.Checks))}
	for name, res := range report.Checks {
		check := HealthCheck{Status: HealthStatusOk, LatencyMs: int(res.Latency.Milliseconds())}
		if !res.OK {
			check.Status = HealthStatusFail
			check.Error = &res.Err
		}
		body.Checks[name] = check
	}
	if !report.OK {
		body.Status = HealthStatusFail
		return GetHealth503JSONResponse{Body: body}, nil
	}
	return GetHealth200JSONResponse{Body: body}, nil
}

// NewHandler assemble le routeur HTTP de la gateway et ses middlewares.
//
// Ordre des middlewares, de l'extérieur vers l'intérieur : traces OpenTelemetry, identifiant de
// requête, journal d'accès, récupération des panics (réponse problem+json), signalement des
// panics au suivi des erreurs, en-têtes de sécurité, refus des corps non JSON, lecture du jeton
// de session, nommage de la trace par route, routeur.
//
// Once a route is chosen, the request is validated against the contract before
// it reaches its handler.
func NewHandler(s *Server, logger *slog.Logger) (http.Handler, error) {
	validate, err := requestValidator()
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()

	strict := NewStrictHandlerWithOptions(s, nil, StrictHTTPServerOptions{
		RequestErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			apperr.WriteProblem(w, r, apperr.New(apperr.RequestInvalid, err.Error()))
		},
		ResponseErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			if code := apperr.From(err).Code; code.HTTP() >= http.StatusInternalServerError && code != apperr.ServerNotImplemented {
				logger.ErrorContext(r.Context(), "request failed", slog.Any("error", err))
			}
			apperr.WriteProblem(w, r, err)
		},
	})
	HandlerWithOptions(strict, StdHTTPServerOptions{
		BaseRouter:  mux,
		Middlewares: []MiddlewareFunc{validate},
		ErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			apperr.WriteProblem(w, r, apperr.New(apperr.RequestInvalid, err.Error()))
		},
	})

	mux.HandleFunc("GET /openapi.yaml", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/yaml")
		_, _ = w.Write(api.OpenAPI)
	})
	mux.HandleFunc("GET /docs", serveDocs)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		apperr.WriteProblem(w, r, apperr.New(apperr.RequestNotFound, "No route matches "+r.Method+" "+r.URL.Path+"."))
	})

	h := securityHeaders(requireJSON(sessionCredential(routeName(mux))))
	h = sentryhttp.New(sentryhttp.Options{Repanic: true}).Handle(h)
	h = recovery(logger, h)
	h = accessLog(logger, h)
	h = requestid.Middleware(h)
	h = otelhttp.NewHandler(h, "gateway")
	return h, nil
}
