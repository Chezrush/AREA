package httpapi_test

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/structpb"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
)

// fakeTemplates records the requests and answers the errors of the workflows it is given.
type fakeTemplates struct{ *fakeWorkflows }

func someTemplate() *workflowv1.Template {
	return &workflowv1.Template{
		Slug: "tell-everyone", Name: &workflowv1.WorkflowText{En: "Tell everyone", Fr: "Préviens tout le monde"},
		Summary: &workflowv1.WorkflowText{En: "Issues", Fr: "Les issues"}, Category: "dev", Color: "curacao",
		ProviderIds: []string{"github", "discord"}, Version: 2, UpdatedOn: "2026-12-27",
	}
}

func (f fakeTemplates) ListTemplates(ctx context.Context, in *workflowv1.ListTemplatesRequest, _ ...grpc.CallOption) (*workflowv1.ListTemplatesResponse, error) {
	if err := f.record(ctx, in); err != nil {
		return nil, err
	}
	return &workflowv1.ListTemplatesResponse{Templates: []*workflowv1.Template{someTemplate()}, NextCursor: "next", Total: 9}, nil
}

func (f fakeTemplates) GetTemplate(ctx context.Context, in *workflowv1.GetTemplateRequest, _ ...grpc.CallOption) (*workflowv1.GetTemplateResponse, error) {
	if err := f.record(ctx, in); err != nil {
		return nil, err
	}
	text := &workflowv1.WorkflowText{En: "a", Fr: "b"}
	return &workflowv1.GetTemplateResponse{
		Template: someTemplate(), Description: text,
		Steps: []*workflowv1.TemplateStep{
			{NodeId: "trigger", Kind: workflowv1.NodeKind_NODE_KIND_TRIGGER, ProviderId: "github", ComponentId: "new_issue", Title: text},
			{NodeId: "c", Kind: workflowv1.NodeKind_NODE_KIND_CONDITION, Title: text},
		},
		Services: []*workflowv1.ServiceRequirement{{ProviderId: "discord", State: workflowv1.ServiceState_SERVICE_STATE_NEEDS_REAUTH, AccountLabel: "ada"}},
		Settings: []*workflowv1.TemplateSetting{
			{Setting: &workflowv1.WorkflowSetting{NodeId: "trigger", Param: "repository", Label: text, Required: true}, Example: "octocat/hello-world"},
			{Setting: &workflowv1.WorkflowSetting{NodeId: "2", Param: "message", Label: text, Required: true}, Suggestion: text},
		},
	}, nil
}

func (f fakeTemplates) GetTemplateCard(ctx context.Context, in *workflowv1.GetTemplateCardRequest, _ ...grpc.CallOption) (*workflowv1.GetTemplateCardResponse, error) {
	if err := f.record(ctx, in); err != nil {
		return nil, err
	}
	return &workflowv1.GetTemplateCardResponse{Template: someTemplate()}, nil
}

func (f fakeTemplates) InstallTemplate(ctx context.Context, in *workflowv1.InstallTemplateRequest, _ ...grpc.CallOption) (*workflowv1.InstallTemplateResponse, error) {
	if err := f.record(ctx, in); err != nil {
		return nil, err
	}
	return &workflowv1.InstallTemplateResponse{Workflow: f.workflow()}, nil
}

func TestInstallTemplate(t *testing.T) {
	params, err := structpb.NewStruct(map[string]any{"repository": "octo/repo"})
	if err != nil {
		t.Fatal(err)
	}
	for body, want := range map[string]*workflowv1.InstallTemplateRequest{
		`{}`: {Slug: "tell-everyone", Language: "en"},
		`{"params":{"trigger":{"repository":"octo/repo"}},"language":"fr","name":"Mine","enabled":true}`: {
			Slug: "tell-everyone", Language: "fr", Name: "Mine", Enabled: true, Params: map[string]*structpb.Struct{"trigger": params},
		},
	} {
		workflows := &fakeWorkflows{}
		res := workflowsCall(t, workflows, http.MethodPost, "/v1/store/templates/tell-everyone/install", body)
		base := &url.URL{Path: "/api/v1/store/templates/tell-everyone/install"}
		location, err := base.Parse(res.header.Get("Location"))
		if err != nil || res.status != http.StatusCreated || location.Path != "/api/v1/workflows/"+workflowID {
			t.Errorf("status %d, location %v, %v: %s", res.status, location, err, res.body)
		}
		wantRequest(t, workflows, want)
	}
}

const templateJSON = `{"category":"dev","color":"curacao","featured":false,"name":{"en":"Tell everyone","fr":"Préviens tout le monde"},` +
	`"serviceIds":["github","discord"],"slug":"tell-everyone","summary":{"en":"Issues","fr":"Les issues"},"updatedOn":"2026-12-27","version":2}`

func TestListTemplates(t *testing.T) {
	workflows := &fakeWorkflows{}
	res := workflowsCall(t, workflows, http.MethodGet, "/v1/store/templates?q=%C3%A9t%C3%A9&category=dev&serviceId=github&limit=3&cursor=abc", "")
	if got := strings.TrimSpace(string(res.body)); res.status != http.StatusOK || got != `{"items":[`+templateJSON+`],"nextCursor":"next","total":9}` {
		t.Errorf("status %d: %s", res.status, got)
	}
	wantRequest(t, workflows, &workflowv1.ListTemplatesRequest{Text: "été", Category: "dev", ProviderId: "github", Limit: 3, Cursor: "abc"})

	if res := workflowsCall(t, &fakeWorkflows{}, http.MethodGet, "/v1/store/templates?q=%ff", ""); res.status != http.StatusBadRequest {
		t.Errorf("text that is not UTF-8: status %d", res.status)
	}
}

func TestGetTemplate(t *testing.T) {
	workflows := &fakeWorkflows{}
	res := workflowsCall(t, workflows, http.MethodGet, "/v1/store/templates/tell-everyone", "")
	const text = `{"en":"a","fr":"b"}`
	want := `{"description":` + text + `,"requiredServices":[{"accountLabel":"ada","serviceId":"discord","state":"needs_reauth"}],"settings":[` +
		`{"example":"octocat/hello-world","label":` + text + `,"nodeId":"trigger","param":"repository","required":true},` +
		`{"label":` + text + `,"nodeId":"2","param":"message","required":true,"suggestion":` + text + `}],"steps":[` +
		`{"componentId":"new_issue","kind":"trigger","nodeId":"trigger","serviceId":"github","title":` + text + `},` +
		`{"kind":"condition","nodeId":"c","title":` + text + `}],"template":` + templateJSON + `}`
	if got := strings.TrimSpace(string(res.body)); res.status != http.StatusOK || got != want {
		t.Errorf("status %d: %s", res.status, got)
	}
	wantRequest(t, workflows, &workflowv1.GetTemplateRequest{Slug: "tell-everyone"})
}
