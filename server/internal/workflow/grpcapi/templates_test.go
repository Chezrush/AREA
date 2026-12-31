package grpcapi_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"uuid"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/testing/protocmp"
	"google.golang.org/protobuf/types/known/structpb"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/workflow/app/portable"
	"github.com/Chezrush/AREA/server/internal/workflow/grpcapi"
)

// noteTemplate is graph as a template: the folder and the text are its settings.
const noteTemplate = `{
  "version": 1, "updatedAt": "2026-12-27", "category": "dev", "color": "curacao",
  "name": {"en": "Notes", "fr": "Des notes"},
  "summary": {"en": "Keeps a note", "fr": "Garde une note"},
  "description": {"en": "Keeps a note of each item", "fr": "Garde une note de chaque élément"},
  "steps": {"trigger": {"en": "New", "fr": "Nouveau"}, "c": {"en": "If", "fr": "Si"}, "2": {"en": "Note", "fr": "Noter"}},
  "settings": [
    {"nodeId": "trigger", "param": "folder", "label": {"en": "Folder", "fr": "Dossier"}, "example": "inbox"},
    {"nodeId": "2", "param": "text", "label": {"en": "Text", "fr": "Texte"}, "suggestion": {"en": "Seen {{ trigger.title }}", "fr": "Vu {{ trigger.title }}"}}
  ],
  "graph": {
    "nodes": [
      {"id": "trigger", "kind": "trigger", "serviceId": "demo", "componentId": "new_item"},
      {"id": "c", "kind": "condition", "condition": {"value": "{{ trigger.title }}", "operator": "equals", "compareTo": ""}},
      {"id": "2", "kind": "reaction", "serviceId": "demo", "componentId": "note"}
    ],
    "edges": [{"from": "trigger", "to": "c", "branch": "next"}, {"from": "c", "to": "2", "branch": "true"}]
  }
}`

func (e *env) templates(t *testing.T) *grpcapi.TemplateServer {
	t.Helper()
	return e.templatesOf(t, noteTemplate)
}

func (e *env) templatesOf(t *testing.T, content string) *grpcapi.TemplateServer {
	t.Helper()
	files := fstest.MapFS{"notes.json": {Data: []byte(content)}}
	official, err := portable.NewTemplates(files, e.portable(), e.store)
	if err != nil {
		t.Fatal(err)
	}
	return grpcapi.NewTemplateServer(official, e.server)
}

func TestInstallGivesAPausedWorkflowToTheUser(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	request := &workflowv1.InstallTemplateRequest{Slug: "notes", Language: "fr", Params: folder(t, "mine"), IdempotencyKey: "k"}
	res, err := e.templates(t).InstallTemplate(as(user), request)
	if err != nil {
		t.Fatal(err)
	}
	got := e.get(t, user, res.GetWorkflow().GetId())
	want := graph(t, "Vu {{ trigger.title }}")
	want.Nodes[0].Params = params(t, map[string]any{"folder": "mine"})
	if diff := cmp.Diff(want, got.GetGraph(), protocmp.Transform()); diff != "" {
		t.Errorf("graph (-want +got):\n%s", diff)
	}
	if got.GetName() != "Des notes" || got.GetDescription() != "Garde une note" || got.GetEnabled() || e.engine.last(t).GetEnabled() {
		t.Errorf("workflow = %v", got)
	}

	second, err := e.templates(t).InstallTemplate(as(user), &workflowv1.InstallTemplateRequest{
		Slug: "notes", Language: "en", Name: "Mine", Enabled: true,
		Params: map[string]*structpb.Struct{"trigger": params(t, map[string]any{"folder": "a"}), "2": params(t, map[string]any{"text": "b"})},
	})
	if err != nil {
		t.Fatal(err)
	}
	if w := second.GetWorkflow(); w.GetName() != "Mine" || !w.GetEnabled() || w.GetGraph().GetNodes()[2].GetParams().AsMap()["text"] != "b" {
		t.Errorf("workflow = %v", w)
	}
}

// The key is looked up before the template: a retry finds the first workflow whatever
// became of the template, and another request with the same key is refused.
func TestARetriedInstallGivesTheFirstWorkflow(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	request := func(change func(*workflowv1.InstallTemplateRequest)) *workflowv1.InstallTemplateRequest {
		r := &workflowv1.InstallTemplateRequest{Slug: "notes", Language: "fr", Params: folder(t, "mine"), IdempotencyKey: "k"}
		change(r)
		return r
	}
	same := func(*workflowv1.InstallTemplateRequest) {}
	first, err := e.templates(t).InstallTemplate(as(user), request(same))
	if err != nil {
		t.Fatal(err)
	}
	if catalogues, lists := e.catalog.catalogues.Load(), e.catalog.lists.Load(); catalogues != 1 || lists != 1 {
		t.Errorf("the catalogue was read %d times and the accounts %d times, want once each", catalogues, lists)
	}

	e.catalog.err = errors.New("down")
	changed := e.templatesOf(t, strings.NewReplacer(`"version": 1`, `"version": 2`, "Vu {{", "Lu {{", "Des notes", "Mes notes").Replace(noteTemplate))
	if again, err := changed.InstallTemplate(as(user), request(same)); err != nil || !proto.Equal(first, again) {
		t.Errorf("after a change of the template: %v, %v", again, err)
	}
	if _, err := e.pool.Exec(t.Context(), "INSERT INTO template_listings (id, slug, published) VALUES (uuidv7(), 'notes', false)"); err != nil {
		t.Fatal(err)
	}
	if again, err := e.templates(t).InstallTemplate(as(user), request(same)); err != nil || !proto.Equal(first, again) {
		t.Errorf("after the template left the Store: %v, %v", again, err)
	}

	for name, change := range map[string]func(*workflowv1.InstallTemplateRequest){
		"slug":     func(r *workflowv1.InstallTemplateRequest) { r.Slug = "other" },
		"language": func(r *workflowv1.InstallTemplateRequest) { r.Language = "en" },
		"params":   func(r *workflowv1.InstallTemplateRequest) { r.Params = folder(t, "other") },
		"name":     func(r *workflowv1.InstallTemplateRequest) { r.Name = "Mine" },
		"enabled":  func(r *workflowv1.InstallTemplateRequest) { r.Enabled = true },
	} {
		_, err := e.templates(t).InstallTemplate(as(user), request(change))
		t.Log(name)
		wantStatus(t, err, codes.FailedPrecondition, "idempotency.key_reused")
	}
	if n := e.count(t, "workflows"); n != 1 {
		t.Errorf("%d workflows", n)
	}
}

func TestARefusedInstallCreatesNothing(t *testing.T) {
	e, user := newEnv(t), uuid.NewV7()
	install := func(request *workflowv1.InstallTemplateRequest) error {
		if request.GetSlug() == "" {
			request.Slug = "notes"
		}
		if request.GetLanguage() == "" {
			request.Language = "en"
		}
		_, err := e.templates(t).InstallTemplate(as(user), request)
		return err
	}
	wantStatus(t, install(&workflowv1.InstallTemplateRequest{Slug: "unknown"}), codes.NotFound, "store.not_found")
	wantStatus(t, install(&workflowv1.InstallTemplateRequest{Language: "de"}), codes.InvalidArgument, "request.invalid")
	_, err := e.templates(t).InstallTemplate(t.Context(), &workflowv1.InstallTemplateRequest{Slug: "notes", Language: "en"})
	wantStatus(t, err, codes.Unauthenticated, "auth.unauthenticated")

	for name, tc := range map[string]struct {
		params map[string]*structpb.Struct
		want   [3]string
	}{
		"setting left out":   {nil, [3]string{"/params/trigger/folder", "validation.required", "trigger"}},
		"setting left empty": {folder(t, ""), [3]string{"/params/trigger/folder", "validation.required", "trigger"}},
		"suggestion emptied": {
			map[string]*structpb.Struct{"trigger": params(t, map[string]any{"folder": "a"}), "2": params(t, map[string]any{"text": ""})},
			[3]string{"/params/2/text", "validation.required", "2"},
		},
		"not a setting": {map[string]*structpb.Struct{"c": params(t, map[string]any{"value": "a"})}, [3]string{"/params/c/value", "validation.invalid", ""}},
	} {
		if diff := cmp.Diff([][3]string{tc.want}, violations(t, install(&workflowv1.InstallTemplateRequest{Params: tc.params}))); diff != "" {
			t.Errorf("%s: violations (-want +got):\n%s", name, diff)
		}
	}

	expired := demoConnected()
	expired[0].Status = connectorv1.ConnectionStatus_CONNECTION_STATUS_NEEDS_REAUTH
	for code, connections := range map[string][]*connectorv1.Connection{"store.service_missing": nil, "connection.needs_reauth": expired} {
		e.catalog.connections = connections
		err := install(&workflowv1.InstallTemplateRequest{Params: folder(t, "mine")})
		wantStatus(t, err, codes.InvalidArgument, "store.service_missing")
		var named []*workflowv1.MissingService
		for _, detail := range status.Convert(err).Details() {
			if missing, ok := detail.(*workflowv1.MissingServices); ok {
				named = missing.GetServices()
			}
		}
		want := []*workflowv1.MissingService{{ProviderId: "demo", Violation: &workflowv1.Violation{Code: code, NodeId: "trigger"}}}
		if diff := cmp.Diff(want, named, protocmp.Transform(), protocmp.IgnoreFields(&workflowv1.Violation{}, "message")); diff != "" {
			t.Errorf("missing services (-want +got):\n%s", diff)
		}
	}

	e.catalog.connections = demoConnected()
	if _, err := e.pool.Exec(t.Context(), "INSERT INTO template_listings (id, slug, published) VALUES (uuidv7(), 'notes', false)"); err != nil {
		t.Fatal(err)
	}
	wantStatus(t, install(&workflowv1.InstallTemplateRequest{Params: folder(t, "mine")}), codes.NotFound, "store.not_found")
	if n := e.count(t, "workflows"); n != 0 {
		t.Errorf("%d workflows created", n)
	}
}

func TestGetTemplateCard(t *testing.T) {
	e := newEnv(t)
	templates := e.templates(t)
	res, err := templates.GetTemplateCard(t.Context(), &workflowv1.GetTemplateCardRequest{Slug: "notes"})
	if err != nil {
		t.Fatal(err)
	}
	if got := res.GetTemplate(); got.GetSlug() != "notes" || got.GetName().GetFr() == "" || len(got.GetProviderIds()) == 0 {
		t.Errorf("card %v", got)
	}
	_, err = templates.GetTemplateCard(t.Context(), &workflowv1.GetTemplateCardRequest{Slug: "other"})
	wantStatus(t, err, codes.NotFound, "store.not_found")
	if _, err := e.pool.Exec(t.Context(), "INSERT INTO template_listings (id, slug, published) VALUES (uuidv7(), 'notes', false)"); err != nil {
		t.Fatal(err)
	}
	_, err = templates.GetTemplateCard(t.Context(), &workflowv1.GetTemplateCardRequest{Slug: "notes"})
	wantStatus(t, err, codes.NotFound, "store.not_found")
}

// The methods without a token are listed one by one: adding one is a decision.
func TestAnonymousMethods(t *testing.T) {
	want := []string{"/area.workflow.v1.WorkflowService/GetVersion", "/area.workflow.v1.TemplateService/GetTemplateCard"}
	if got := grpcapi.AnonymousMethods(); !slices.Equal(got, want) {
		t.Errorf("anonymous methods: %v", got)
	}
}
