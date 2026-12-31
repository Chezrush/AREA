package httpapi_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	"github.com/Chezrush/AREA/server/internal/gateway/httpapi"
)

type fakeConnector struct {
	// Nil in the tests that do not reach a connection route.
	*fakeConnections
	catalog *connectorv1.GetCatalogResponse
	err     error
}

func (f fakeConnector) GetCatalog(context.Context, *connectorv1.GetCatalogRequest, ...grpc.CallOption) (*connectorv1.GetCatalogResponse, error) {
	return f.catalog, f.err
}

// newServer is a gateway on the given fakes, with an empty catalogue.
func newServer(checker httpapi.HealthChecker, identity httpapi.Identity) *httpapi.Server {
	empty := fakeConnector{
		fakeConnections: &fakeConnections{},
		catalog:         &connectorv1.GetCatalogResponse{SchemaVersion: 1, CatalogVersion: "v1"},
	}
	return httpapi.NewServer(checker, identity, time.Second, empty, time.Second, &fakeWorkflows{}, time.Second, &fakeRuns{}, time.Second, oauthSettings, noLimits()).
		WithFiles(fakeFiles{&fakeWorkflows{}}).WithTemplates(fakeTemplates{&fakeWorkflows{}}).WithShareImages(fakeShareImages{}, time.Second, slog.New(slog.DiscardHandler))
}

func someCatalog(t *testing.T) *connectorv1.GetCatalogResponse {
	t.Helper()
	schema, err := structpb.NewStruct(map[string]any{
		"type":     "object",
		"required": []any{"count"},
		"properties": map[string]any{"count": map[string]any{
			"type": "integer", "label": map[string]any{"en": "Count", "fr": "Nombre"}, "maximum": 16777217,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	text := &connectorv1.LocalizedText{En: "en", Fr: "fr"}
	return &connectorv1.GetCatalogResponse{
		SchemaVersion:  1,
		CatalogVersion: "abc",
		Providers: []*connectorv1.Provider{{
			Id: "github", Name: text, Description: text, AuthType: connectorv1.AuthType_AUTH_TYPE_OAUTH2,
			Category: "dev", Display: &connectorv1.Display{Mark: "Gh", Color: "cassis"},
			Permissions: []*connectorv1.Permission{{Scope: "public_repo", Description: &connectorv1.LocalizedText{En: "Read", Fr: "Lire"}}},
			Actions: []*connectorv1.Action{{
				Id: "new_issue", Description: text, ParamsSchema: schema,
				Outputs: map[string]connectorv1.OutputType{"opened_at": connectorv1.OutputType_OUTPUT_TYPE_DATETIME},
			}},
			Reactions: []*connectorv1.Reaction{{Id: "comment", Description: text, ParamsSchema: schema}},
		}, {
			Id: "clock", Name: text, AuthType: connectorv1.AuthType_AUTH_TYPE_NONE,
		}},
	}
}

func about(t *testing.T, connector fakeConnector, ifNoneMatch string) response {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/about.json", nil)
	if ifNoneMatch != "" {
		req.Header.Set("If-None-Match", ifNoneMatch)
	}
	server := httpapi.NewServer(fakeChecker{}, &fakeIdentity{}, time.Second, connector, time.Second, &fakeWorkflows{}, time.Second, &fakeRuns{}, time.Second, oauthSettings, noLimits())
	return serveRequest(t, loadContract(t), server, req)
}

func TestAboutServesTheCatalogue(t *testing.T) {
	res := about(t, fakeConnector{catalog: someCatalog(t)}, "")
	if res.status != http.StatusOK {
		t.Fatalf("status %d: %s", res.status, res.body)
	}
	if etag, cache := res.header.Get("ETag"), res.header.Get("Cache-Control"); etag != `"abc"` || cache != "no-cache" {
		t.Errorf("ETag %q, Cache-Control %q", etag, cache)
	}
	var body httpapi.About
	if err := json.Unmarshal(res.body, &body); err != nil {
		t.Fatal(err)
	}
	if body.SchemaVersion != 1 || body.CatalogVersion != "abc" || len(body.Services) != 2 {
		t.Fatalf("about: %s", res.body)
	}
	github := body.Services[0]
	if github.Auth.Type != httpapi.ServiceAuthTypeOauth2 || len(github.Actions) != 1 || len(github.Reactions) != 1 {
		t.Fatalf("service: %+v", github)
	}
	if github.Category == nil || *github.Category != "dev" || github.Display == nil || *github.Display != (httpapi.ServiceDisplay{Mark: "Gh", Color: httpapi.ServiceDisplayColorCassis}) {
		t.Errorf("presentation: %s", res.body)
	}
	if want := (httpapi.Permission{Scope: "public_repo", Description: httpapi.LocalizedText{En: "Read", Fr: "Lire"}}); github.Permissions == nil || !slices.Equal(*github.Permissions, []httpapi.Permission{want}) {
		t.Errorf("permissions: %s", res.body)
	}
	if clock := body.Services[1]; clock.Category != nil || clock.Display != nil || clock.Permissions != nil {
		t.Errorf("a service without presentation: %+v", clock)
	}
	action := github.Actions[0]
	if action.Outputs["opened_at"] != httpapi.ComponentOutputsDatetime {
		t.Errorf("outputs: %v", action.Outputs)
	}
	count := action.Params.Properties["count"]
	if count.Label == nil || count.Label.Fr != "Nombre" || count.Maximum == nil || *count.Maximum != 16777217 {
		t.Errorf("parameter: %s", res.body)
	}
}

// A color that only a newer connector knows leaves the rest of the catalogue readable.
func TestAboutWithAnUnknownColor(t *testing.T) {
	catalog := someCatalog(t)
	catalog.Providers[0].Display.Color = "menthe"
	res := about(t, fakeConnector{catalog: catalog}, "")
	var body httpapi.About
	if err := json.Unmarshal(res.body, &body); err != nil || res.status != http.StatusOK || body.Services[0].Display != nil {
		t.Errorf("status %d, %v: %s", res.status, err, res.body)
	}
}

func TestAboutNotModified(t *testing.T) {
	connector := fakeConnector{catalog: someCatalog(t)}
	for _, known := range []string{`"abc"`, `W/"abc"`, `"old", "abc"`, `*`} {
		res := about(t, connector, known)
		if res.status != http.StatusNotModified || len(res.body) != 0 || res.header.Get("ETag") != `"abc"` {
			t.Errorf("If-None-Match %s: status %d, body %q", known, res.status, res.body)
		}
	}
	for _, known := range []string{`"old"`, `abc`} {
		if res := about(t, connector, known); res.status != http.StatusOK {
			t.Errorf("If-None-Match %s: status %d", known, res.status)
		}
	}
}

func TestAboutWhenConnectorIsDown(t *testing.T) {
	res := about(t, fakeConnector{err: status.Error(codes.Unavailable, "down")}, "")
	assertProblem(t, res, http.StatusServiceUnavailable, "server.unavailable")
}
