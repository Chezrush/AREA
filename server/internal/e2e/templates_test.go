package e2e

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"google.golang.org/protobuf/types/known/structpb"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	"github.com/Chezrush/AREA/server/internal/gateway/httpapi"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/templates"
)

// officialTemplate is what these tests need of a file: its graph has the fields of
// the public API.
type officialTemplate struct {
	Name, Summary map[string]string
	Settings      []officialSetting
	Graph         httpapi.Graph
}

type officialSetting struct {
	NodeID     string `json:"nodeId"`
	Param      string
	Suggestion map[string]string
	Example    string
}

// componentKey names an action or a reaction.
type componentKey struct{ service, component string }

// personalParams reads from the real catalogue the parameters that belong to an account.
func personalParams(t *testing.T, s *stack) map[componentKey][]string {
	t.Helper()
	catalogue, err := s.connector.GetCatalog(s.ctx, &connectorv1.GetCatalogRequest{})
	if err != nil {
		t.Fatal(err)
	}
	personal := map[componentKey][]string{}
	add := func(service, component string, schema *structpb.Struct) {
		for name, property := range schema.GetFields()["properties"].GetStructValue().GetFields() {
			if property.GetStructValue().GetFields()["personal"].GetBoolValue() {
				of := componentKey{service, component}
				personal[of] = append(personal[of], name)
			}
		}
	}
	for _, provider := range catalogue.GetProviders() {
		for _, action := range provider.GetActions() {
			add(provider.GetId(), action.GetId(), action.GetParamsSchema())
		}
		for _, reaction := range provider.GetReactions() {
			add(provider.GetId(), reaction.GetId(), reaction.GetParamsSchema())
		}
	}
	if len(personal) == 0 {
		t.Fatal("the catalogue marks no parameter as personal")
	}
	return personal
}

func readTemplate(t *testing.T, name string) officialTemplate {
	t.Helper()
	content, err := templates.FS.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	var read officialTemplate
	if err := json.Unmarshal(content, &read); err != nil {
		t.Fatal(err)
	}
	return read
}

// Every official template, in each language, is saved through the real validation
// with the real catalogue: a change of the catalogue that breaks one fails here.
func TestEveryOfficialTemplateIsAValidWorkflow(t *testing.T) {
	s := newStack(t, bugTriage(t), nil)
	files, err := templates.FS.ReadDir(".")
	if err != nil || len(files) == 0 {
		t.Fatalf("%d templates, %v", len(files), err)
	}
	personal := personalParams(t, s)
	for _, file := range files {
		official := readTemplate(t, file.Name())
		for _, node := range official.Graph.Nodes {
			if node.ServiceId == nil || node.ComponentId == nil {
				continue
			}
			for _, param := range personal[componentKey{*node.ServiceId, *node.ComponentId}] {
				if !slices.ContainsFunc(official.Settings, func(s officialSetting) bool { return s.NodeID == node.Id && s.Param == param }) {
					t.Errorf("%s: %s.%s belongs to an account, so it has to be a setting", file.Name(), node.Id, param)
				}
			}
		}
		for _, language := range []string{"en", "fr"} {
			official := readTemplate(t, file.Name())
			for _, setting := range official.Settings {
				i := slices.IndexFunc(official.Graph.Nodes, func(n httpapi.Node) bool { return n.Id == setting.NodeID })
				value := setting.Example
				if suggested := setting.Suggestion[language]; suggested != "" {
					value = suggested
				}
				(*official.Graph.Nodes[i].Params)[setting.Param] = value
			}
			body, err := json.Marshal(map[string]any{
				"name": official.Name[language], "description": official.Summary[language], "enabled": false, "graph": official.Graph,
			})
			if err != nil {
				t.Fatal(err)
			}
			if res := s.call(t, http.MethodPost, "/v1/workflows", body); res.Code != http.StatusCreated {
				t.Errorf("%s in %s: status %d: %s", file.Name(), language, res.Code, res.Body)
			}
		}
	}
}

// GitHub and Discord are connected in the stack, Google is not.
func TestATemplateTellsWhatTheUserHasToConnectAndToFillIn(t *testing.T) {
	s := newStack(t, bugTriage(t), nil)
	res := s.call(t, http.MethodGet, "/v1/store/templates/book-the-hour", nil)
	var detail httpapi.TemplateDetail
	if err := json.Unmarshal(res.Body.Bytes(), &detail); err != nil || res.Code != http.StatusOK {
		t.Fatalf("status %d: %s", res.Code, res.Body)
	}
	states := map[string]httpapi.RequiredServiceState{}
	for _, service := range detail.RequiredServices {
		states[service.ServiceId] = service.State
	}
	if len(states) != 2 || states["github"] != httpapi.RequiredServiceStateConnected || states["google"] != httpapi.RequiredServiceStateMissing {
		t.Errorf("services = %v", states)
	}
	if len(detail.Steps) != 2 || detail.Steps[0].Title.Fr != "Une issue est ouverte" || *detail.Steps[1].ServiceId != "google" {
		t.Errorf("steps = %+v", detail.Steps)
	}
	if len(detail.Settings) != 2 || !detail.Settings[0].Required || detail.Settings[0].Param != "repository" || detail.Settings[1].Suggestion == nil {
		t.Errorf("settings = %+v", detail.Settings)
	}

	var page httpapi.TemplatePage
	res = s.call(t, http.MethodGet, "/v1/store/templates?category=dev&limit=1", nil)
	if err := json.Unmarshal(res.Body.Bytes(), &page); err != nil || res.Code != http.StatusOK {
		t.Fatalf("status %d: %s", res.Code, res.Body)
	}
	if len(page.Items) != 1 || !page.Items[0].Featured || page.Total != 3 || page.NextCursor == nil {
		t.Errorf("page = %+v", page)
	}

	res = s.call(t, http.MethodGet, "/v1/store/templates/unknown", nil)
	if res.Code != http.StatusNotFound || !strings.Contains(res.Body.String(), "store.not_found") {
		t.Errorf("unknown template: status %d: %s", res.Code, res.Body)
	}
}

// GitHub and Discord are connected in the stack: the template that needs them is
// installed with the words of the user, the one that needs Google is refused.
func TestInstallingATemplateWithTheConnectionsOfTheUser(t *testing.T) {
	s := newStack(t, bugTriage(t), nil)
	res := s.call(t, http.MethodPost, "/v1/store/templates/no-bug-unnoticed/install",
		[]byte(`{"language":"fr","params":{"trigger":{"repository":"octo/repo"}}}`))
	var created httpapi.Workflow
	if err := json.Unmarshal(res.Body.Bytes(), &created); err != nil || res.Code != http.StatusCreated {
		t.Fatalf("status %d: %s", res.Code, res.Body)
	}
	message, _ := (*created.Graph.Nodes[2].Params)["message"].(string)
	if created.Name != "Aucun bug ne passe inaperçu" || created.Enabled || !strings.HasPrefix(message, "Nouveau bug dans") {
		t.Errorf("installed %+v", created)
	}

	res = s.call(t, http.MethodPost, "/v1/store/templates/book-the-hour/install", []byte(`{"params":{"trigger":{"repository":"octo/repo"}}}`))
	var problem apperr.Problem
	if err := json.Unmarshal(res.Body.Bytes(), &problem); err != nil || res.Code != http.StatusUnprocessableEntity {
		t.Fatalf("without Google: status %d: %s", res.Code, res.Body)
	}
	if problem.Code != apperr.StoreServiceMissing || len(problem.Errors) != 1 || problem.Errors[0].ServiceID != "google" {
		t.Errorf("without Google: %s", res.Body)
	}
	var page httpapi.WorkflowPage
	if err := json.Unmarshal(s.call(t, http.MethodGet, "/v1/workflows", nil).Body.Bytes(), &page); err != nil || len(page.Items) != 2 {
		t.Errorf("%d workflows, %v: want the one of the stack and the installed one", len(page.Items), err)
	}
}
