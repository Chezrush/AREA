package httpapi

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	sentryhttp "github.com/getsentry/sentry-go/http"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"github.com/Chezrush/AREA/server/api"
	"github.com/Chezrush/AREA/server/internal/gateway/health"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

// HealthChecker gives the state of the internal services.
type HealthChecker interface {
	Check(ctx context.Context) health.Report
}

// Server implements StrictServerInterface, generated from api/openapi.yaml: an operation added to the
// contract and not implemented here breaks the build.
type Server struct {
	health           HealthChecker
	identity         Identity
	identityTimeout  time.Duration
	connector        Connector
	connectorTimeout time.Duration
	oauth            OAuthSettings
	workflows        Workflows
	workflowTimeout  time.Duration
	templates        Templates
	files            WorkflowFiles
	runs             Runs
	runsTimeout      time.Duration
	auth             AuthLimits
	shareImages      ShareImages
	// shareImagesLogger gets the drawings that fail.
	shareImagesLogger *slog.Logger
	shareImageTimeout time.Duration

	// HideDocs answers 404 on /docs and on /openapi.yaml, the contract that the page displays.
	HideDocs bool
}

var _ StrictServerInterface = (*Server)(nil)

// NewServer returns the implementation of the API. identityTimeout,
// connectorTimeout and workflowTimeout bound each call to the service they name, except the end of an authorization,
// which oauth bounds. runsTimeout bounds a whole request about runs, which asks engine and workflow.
// auth limits the attempts to register and to log in.
func NewServer(h HealthChecker, identity Identity, identityTimeout time.Duration, connector Connector, connectorTimeout time.Duration, workflows Workflows, workflowTimeout time.Duration, runs Runs, runsTimeout time.Duration, oauth OAuthSettings, auth AuthLimits) *Server {
	return &Server{
		health: h, identity: identity, identityTimeout: identityTimeout,
		connector: connector, connectorTimeout: connectorTimeout, oauth: oauth,
		workflows: workflows, workflowTimeout: workflowTimeout,
		runs: runs, runsTimeout: runsTimeout,
		auth: auth,
	}
}

// GetHealth implements GET /health.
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

// statusClientClosedRequest is the nginx status of a request whose client left: only the access log and the metrics see it.
const statusClientClosedRequest = 499

// unreadableParameter names the parameter that the generated binding refused, without the text of its parser.
func unreadableParameter(err error) error {
	var name string
	var format *InvalidParamFormatError
	var required *RequiredParamError
	var tooMany *TooManyValuesForParamError
	switch {
	case errors.As(err, &format):
		name = format.ParamName
	case errors.As(err, &required):
		name = required.ParamName
	case errors.As(err, &tooMany):
		name = tooMany.ParamName
	default:
		return apperr.Wrap(apperr.RequestInvalid, err, "A parameter is invalid.")
	}
	return apperr.Wrap(apperr.RequestInvalid, err, "The parameter "+name+" is invalid.")
}

// NewHandler assembles the HTTP router of the gateway and its middlewares.
//
// Order of the middlewares, from the outside in: OpenTelemetry traces, request identifier, access
// log, panic recovery (problem+json response), panic report to error tracking, security headers,
// refusal of bodies that are not JSON, reading of the session token, naming of the trace after the
// route, router.
// The address of the caller is read before the route is chosen.
//
// Once a route is chosen, its session is checked if the contract asks for one,
// then the request is validated against the contract before it reaches its
// handler. A request without a session is told nothing else about itself.
func NewHandler(s *Server, logger *slog.Logger) (http.Handler, error) {
	doc, err := openapi3.NewLoader().LoadFromData(api.OpenAPI)
	if err != nil {
		return nil, fmt.Errorf("load the API contract: %w", err)
	}
	writeError := func(w http.ResponseWriter, r *http.Request, err error) {
		if errors.Is(r.Context().Err(), context.Canceled) {
			logger.InfoContext(r.Context(), "client left before the response", slog.Any("error", err))
			w.WriteHeader(statusClientClosedRequest)
			return
		}
		if code := apperr.From(err).Code; code.HTTP() >= http.StatusInternalServerError && code != apperr.ServerNotImplemented {
			logger.ErrorContext(r.Context(), "request failed", slog.Any("error", err))
		}
		apperr.WriteProblem(w, r, err)
	}
	mux := http.NewServeMux()

	strict := NewStrictHandlerWithOptions(s, nil, StrictHTTPServerOptions{
		RequestErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			writeError(w, r, apperr.Wrap(apperr.RequestInvalid, err, "The request body cannot be read."))
		},
		ResponseErrorHandlerFunc: writeError,
	})
	HandlerWithOptions(strict, StdHTTPServerOptions{
		BaseRouter:  guardedMux{ServeMux: mux, guard: s.authenticator(doc, writeError)},
		Middlewares: []MiddlewareFunc{requestValidator(doc, make(validationSlots, maxLargeValidations), writeError)},
		ErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			writeError(w, r, unreadableParameter(err))
		},
	})

	if !s.HideDocs {
		mux.HandleFunc("GET /openapi.yaml", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/yaml")
			_, _ = w.Write(api.OpenAPI)
		})
		mux.HandleFunc("GET /docs", serveDocs)
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		apperr.WriteProblem(w, r, apperr.New(apperr.RequestNotFound, "No route matches "+r.Method+" "+r.URL.Path+"."))
	})

	h := securityHeaders(requireJSON(sessionCredential(clientAddress(s.auth.TrustedProxyHops, routeName(mux)))))
	h = sentryhttp.New(sentryhttp.Options{Repanic: true}).Handle(h)
	h = recovery(logger, h)
	h = accessLog(logger, h)
	h = requestid.Middleware(h)
	// The health probes would count as user traffic, and turn one internal service down into an
	// incident of the API.
	h = otelhttp.NewHandler(h, "gateway", otelhttp.WithFilter(func(r *http.Request) bool {
		return r.URL.Path != "/health"
	}))
	return h, nil
}
