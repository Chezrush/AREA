package httpapi_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/gorillamux"

	"github.com/Chezrush/AREA/server/api"
	"github.com/Chezrush/AREA/server/internal/gateway/health"
	"github.com/Chezrush/AREA/server/internal/gateway/httpapi"
	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

// Conformance test: each real response of the gateway is validated against api/openapi.yaml
// (status, headers, Content-Type, body schema), and the test fails when the implementation and the
// description diverge. The checks and one case per response of the contract are in
// conformance_test.go.

type fakeChecker struct{ report health.Report }

func (f fakeChecker) Check(context.Context) health.Report { return f.report }

func loadDocument(t *testing.T) *openapi3.T {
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
	return doc
}

func loadContract(t *testing.T) routers.Router {
	t.Helper()
	router, err := gorillamux.NewRouter(loadDocument(t))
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
	return serveBody(t, router, checker, method, path, "")
}

// serveBody is serve with a JSON request body, sent when not empty.
func serveBody(t *testing.T, router routers.Router, checker httpapi.HealthChecker, method, path, body string) response {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	return serveRequest(t, router, newServer(checker, &fakeIdentity{}), req)
}

// serveRequest sends req to a gateway on server and checks the response against the contract.
func serveRequest(t *testing.T, router routers.Router, server *httpapi.Server, req *http.Request) response {
	t.Helper()
	method, path := req.Method, req.URL.Path
	h, err := httpapi.NewHandler(server, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	// Result holds the headers as they were sent, not those set after the status.
	sent := rec.Result()
	defer func() { _ = sent.Body.Close() }()
	res := response{status: sent.StatusCode, header: sent.Header, body: rec.Body.Bytes()}

	if res.header.Get(requestid.Header) == "" {
		t.Errorf("%s %s : en-tête %s absent", method, path, requestid.Header)
	}

	route, params, err := router.FindRoute(req)
	if err != nil {
		return res // route hors contrat (404, /docs...) : vérifiée par le test qui l'appelle
	}
	for _, divergence := range divergences(t.Context(), req, route, params, res) {
		t.Errorf("%s %s: the response diverges from the contract: %s", method, path, divergence)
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
	if report.Status != httpapi.HealthStatusFail || report.Checks["identity"].Error == nil {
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
	if p.Status != http.StatusNotFound || p.Type != "about:blank" || p.Code != "request.not_found" || p.RequestId == nil {
		t.Fatalf("problem inattendu : %+v", p)
	}
}

// implemented lists the operations that have a real handler, and therefore their own tests.
var implemented = map[string]bool{
	"getHealth": true, "register": true, "confirmEmail": true,
	"login": true, "logout": true, "getMe": true, "getAbout": true,
	"listConnections": true, "startConnection": true, "oauthCallback": true,
	"listWorkflows": true, "createWorkflow": true, "getWorkflow": true, "updateWorkflow": true,
	"setWorkflowEnabled": true, "deleteWorkflow": true,
	"listRuns": true, "getRun": true, "getRunStats": true,
}

// validBodies holds a request body that the contract accepts, per operation.
var validBodies = map[string]string{
	"startConnection":    `{"serviceId":"github"}`,
	"createWorkflow":     workflowBody,
	"updateWorkflow":     workflowBody,
	"setWorkflowEnabled": `{"enabled":true}`,
}

const workflowBody = `{"name":"a","graph":{"nodes":[{"id":"trigger","kind":"trigger"}],"edges":[]}}`

// public lists the operations that need no session. Adding one here is adding
// it to the attack surface.
var public = map[string]bool{
	"getHealth": true, "getAbout": true, "register": true, "confirmEmail": true,
	"login": true, "oauthCallback": true,
}

// eachOperation runs test once for every operation of the contract, with a URL
// whose parameters are well formed.
func eachOperation(t *testing.T, test func(t *testing.T, id, method, url string)) {
	t.Helper()
	params := regexp.MustCompile(`\{[^}]+\}`)
	for path, item := range loadDocument(t).Paths.Map() {
		for method, op := range item.Operations() {
			url := params.ReplaceAllString(path, "0198c0de-0000-7000-8000-000000000000")
			if op.OperationID == "oauthCallback" {
				url += "?state=a&code=b"
			}
			t.Run(op.OperationID, func(t *testing.T) { test(t, op.OperationID, method, url) })
		}
	}
}

func TestOnlyThePublicOperationsWorkWithoutASession(t *testing.T) {
	router := loadContract(t)
	eachOperation(t, func(t *testing.T, id, method, url string) {
		res := serveBody(t, router, fakeChecker{report: health.Report{OK: true}}, method, url, validBodies[id])
		if !public[id] {
			assertProblem(t, res, http.StatusUnauthorized, "auth.unauthenticated")
			return
		}
		if res.status == http.StatusUnauthorized {
			t.Fatalf("a public operation asks for a session: %s", res.body)
		}
	})
}

// Every other operation of the contract must answer a documented 501, not crash.
func TestUnimplementedOperationsMatchContract(t *testing.T) {
	router := loadContract(t)
	eachOperation(t, func(t *testing.T, id, method, url string) {
		if !implemented[id] {
			res := serveSignedIn(t, router, method, url, validBodies[id])
			assertProblem(t, res, http.StatusNotImplemented, "server.not_implemented")
		}
	})
}

// serveSignedIn is serveBody with a live session.
func serveSignedIn(t *testing.T, router routers.Router, method, path, body string) response {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Authorization", "Bearer live")
	identity := &fakeIdentity{live: map[string]bool{"live": true}}
	return serveRequest(t, router, newServer(fakeChecker{}, identity), req)
}

func TestInvalidRequestIsProblemJSON(t *testing.T) {
	router := loadContract(t)
	tests := map[string]struct{ method, path, body string }{
		"malformed path parameter": {http.MethodGet, "/v1/runs/not-a-uuid", ""},
		"malformed query":          {http.MethodGet, "/v1/workflows?limit=many", ""},
		"malformed body":           {http.MethodPost, "/v1/auth/login", "{"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			res := serveSignedIn(t, router, tt.method, tt.path, tt.body)
			assertProblem(t, res, http.StatusBadRequest, "request.invalid")
		})
	}
}

func assertProblem(t *testing.T, res response, status int, code string) {
	t.Helper()
	var p httpapi.Problem
	if err := json.Unmarshal(res.body, &p); err != nil {
		t.Fatalf("body %q: %v", res.body, err)
	}
	if res.status != status || p.Code != code {
		t.Fatalf("status %d, code %q, want %d, %q", res.status, p.Code, status, code)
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

func TestDocsCanBeHidden(t *testing.T) {
	router := loadContract(t)
	server := newServer(fakeChecker{}, &fakeIdentity{})
	server.HideDocs = true
	for _, path := range []string{"/openapi.yaml", "/docs"} {
		res := serveRequest(t, router, server, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
		assertProblem(t, res, http.StatusNotFound, "request.not_found")
	}
}
