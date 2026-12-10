package httpapi_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/gorillamux"

	"github.com/Chezrush/AREA/server/api"
	"github.com/Chezrush/AREA/server/internal/gateway/health"
	"github.com/Chezrush/AREA/server/internal/gateway/httpapi"
	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

// Test de conformité : chaque réponse réelle de la gateway est validée contre api/openapi.yaml
// (statut, en-têtes, Content-Type, schéma du corps). Le test échoue si l'implémentation et la
// description divergent.

type fakeChecker struct{ report health.Report }

func (f fakeChecker) Check(context.Context) health.Report { return f.report }

func loadContract(t *testing.T) routers.Router {
	t.Helper()
	doc, err := openapi3.NewLoader().LoadFromData(api.OpenAPI)
	if err != nil {
		t.Fatalf("chargement du contrat: %v", err)
	}
	if err := doc.Validate(t.Context()); err != nil {
		t.Fatalf("contrat invalide: %v", err)
	}
	// Le contrat déclare le serveur « /api » (préfixe ajouté par Traefik) ; la gateway, elle, sert
	// ses routes à la racine.
	doc.Servers = openapi3.Servers{{URL: "/"}}
	router, err := gorillamux.NewRouter(doc)
	if err != nil {
		t.Fatal(err)
	}
	return router
}

// response est une réponse de la gateway, déjà lue.
type response struct {
	status int
	header http.Header
	body   []byte
}

// serve envoie une requête à la gateway et vérifie la réponse contre le contrat.
func serve(t *testing.T, router routers.Router, checker httpapi.HealthChecker, method, path string) response {
	t.Helper()
	h := httpapi.NewHandler(httpapi.NewServer(checker), slog.New(slog.DiscardHandler))
	req := httptest.NewRequestWithContext(t.Context(), method, path, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	res := response{status: rec.Code, header: rec.Header(), body: rec.Body.Bytes()}

	if res.header.Get(requestid.Header) == "" {
		t.Errorf("%s %s : en-tête %s absent", method, path, requestid.Header)
	}

	route, params, err := router.FindRoute(req)
	if err != nil {
		return res // route hors contrat (404, /docs...) : vérifiée par le test qui l'appelle
	}
	input := &openapi3filter.ResponseValidationInput{
		RequestValidationInput: &openapi3filter.RequestValidationInput{Request: req, PathParams: params, Route: route},
		Status:                 res.status,
		Header:                 res.header,
		Options:                &openapi3filter.Options{IncludeResponseStatus: true},
	}
	input.SetBodyBytes(res.body)
	if err := openapi3filter.ValidateResponse(t.Context(), input); err != nil {
		t.Errorf("%s %s : réponse non conforme au contrat : %v", method, path, err)
	}
	return res
}

func TestHealthOKMatchesContract(t *testing.T) {
	router := loadContract(t)
	checker := fakeChecker{health.Report{OK: true, Checks: map[string]health.Result{
		"identity": {OK: true, Latency: 3 * time.Millisecond},
	}}}
	res := serve(t, router, checker, http.MethodGet, "/health")
	if res.status != http.StatusOK {
		t.Fatalf("statut %d, attendu 200", res.status)
	}
}

func TestHealthFailMatchesContract(t *testing.T) {
	router := loadContract(t)
	checker := fakeChecker{health.Report{OK: false, Checks: map[string]health.Result{
		"identity": {OK: false, Latency: 2 * time.Second, Err: "DeadlineExceeded"},
	}}}
	res := serve(t, router, checker, http.MethodGet, "/health")
	if res.status != http.StatusServiceUnavailable {
		t.Fatalf("statut %d, attendu 503", res.status)
	}
	var report httpapi.HealthReport
	if err := json.Unmarshal(res.body, &report); err != nil {
		t.Fatal(err)
	}
	if report.Status != httpapi.Fail || report.Checks["identity"].Error == nil {
		t.Fatalf("rapport inattendu : %+v", report)
	}
}

func TestUnknownRouteIsProblemJSON(t *testing.T) {
	router := loadContract(t)
	res := serve(t, router, fakeChecker{}, http.MethodGet, "/nexiste-pas")
	if res.status != http.StatusNotFound {
		t.Fatalf("statut %d, attendu 404", res.status)
	}
	if ct := res.header.Get("Content-Type"); ct != "application/problem+json" {
		t.Fatalf("Content-Type %q, attendu application/problem+json", ct)
	}
	var p httpapi.Problem
	if err := json.Unmarshal(res.body, &p); err != nil {
		t.Fatal(err)
	}
	if p.Status != http.StatusNotFound || p.Type != "about:blank" || p.RequestId == nil {
		t.Fatalf("problem inattendu : %+v", p)
	}
}

func TestOpenAPIAndDocsAreServed(t *testing.T) {
	router := loadContract(t)
	for path, ct := range map[string]string{"/openapi.yaml": "application/yaml", "/docs": "text/html; charset=utf-8"} {
		res := serve(t, router, fakeChecker{}, http.MethodGet, path)
		if res.status != http.StatusOK || res.header.Get("Content-Type") != ct {
			t.Errorf("%s : statut %d, Content-Type %q", path, res.status, res.header.Get("Content-Type"))
		}
	}
}
