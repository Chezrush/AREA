package httpapi

import (
	"context"
	"fmt"
	"time"
	"unicode/utf8"

	openapitypes "github.com/oapi-codegen/runtime/types"
	"google.golang.org/grpc"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

// Templates is what the gateway asks workflow about the Store.
type Templates interface {
	ListTemplates(ctx context.Context, in *workflowv1.ListTemplatesRequest, opts ...grpc.CallOption) (*workflowv1.ListTemplatesResponse, error)
	GetTemplate(ctx context.Context, in *workflowv1.GetTemplateRequest, opts ...grpc.CallOption) (*workflowv1.GetTemplateResponse, error)
	GetTemplateCard(ctx context.Context, in *workflowv1.GetTemplateCardRequest, opts ...grpc.CallOption) (*workflowv1.GetTemplateCardResponse, error)
	InstallTemplate(ctx context.Context, in *workflowv1.InstallTemplateRequest, opts ...grpc.CallOption) (*workflowv1.InstallTemplateResponse, error)
}

// WithTemplates gives the server the client of the Store. Call it before serving.
func (s *Server) WithTemplates(templates Templates) *Server {
	s.templates = templates
	return s
}

// ListTemplates implements GET /v1/store/templates.
func (s *Server) ListTemplates(ctx context.Context, request ListTemplatesRequestObject) (ListTemplatesResponseObject, error) {
	given := request.Params
	ask := &workflowv1.ListTemplatesRequest{
		Text: valueOf(given.Q), Category: valueOf(given.Category), ProviderId: valueOf(given.ServiceId), Cursor: valueOf(given.Cursor),
		Limit: int32(valueOf(given.Limit)), //nolint:gosec // G115: the contract bounds it to 100
	}
	if !utf8.ValidString(ask.GetText()) || !utf8.ValidString(ask.GetCursor()) {
		return nil, apperr.New(apperr.RequestInvalid, "The query is not UTF-8.")
	}
	ctx, cancel := context.WithTimeout(ctx, s.workflowTimeout)
	defer cancel()
	res, err := s.templates.ListTemplates(ctx, ask)
	if err != nil {
		return nil, err
	}
	page := TemplatePage{Items: []Template{}, Total: int(res.GetTotal())}
	for _, t := range res.GetTemplates() {
		item, err := templateBody(t)
		if err != nil {
			return nil, err
		}
		page.Items = append(page.Items, item)
	}
	if next := res.GetNextCursor(); next != "" {
		page.NextCursor = &next
	}
	id := requestid.FromContext(ctx)
	return ListTemplates200JSONResponse{Body: page, Headers: ListTemplates200ResponseHeaders{XRequestID: &id}}, nil
}

// GetTemplate implements GET /v1/store/templates/{slug}.
func (s *Server) GetTemplate(ctx context.Context, request GetTemplateRequestObject) (GetTemplateResponseObject, error) {
	ctx, cancel := context.WithTimeout(ctx, s.workflowTimeout)
	defer cancel()
	res, err := s.templates.GetTemplate(ctx, &workflowv1.GetTemplateRequest{Slug: request.Slug})
	if err != nil {
		return nil, err
	}
	body, err := templateDetailBody(res)
	if err != nil {
		return nil, err
	}
	id := requestid.FromContext(ctx)
	return GetTemplate200JSONResponse{Body: body, Headers: GetTemplate200ResponseHeaders{XRequestID: &id}}, nil
}

// InstallTemplate implements POST /v1/store/templates/{slug}/install.
func (s *Server) InstallTemplate(ctx context.Context, request InstallTemplateRequestObject) (InstallTemplateResponseObject, error) {
	params, err := settingsProto(request.Body.Params)
	if err != nil {
		return nil, err
	}
	key, err := idempotencyKey(request.Params.IdempotencyKey)
	if err != nil {
		return nil, err
	}
	language := InstallTemplateJSONBodyLanguageEn
	if request.Body.Language != nil {
		language = *request.Body.Language
	}
	ctx, cancel := context.WithTimeout(ctx, s.workflowTimeout)
	defer cancel()
	res, err := s.templates.InstallTemplate(ctx, &workflowv1.InstallTemplateRequest{
		Slug: request.Slug, Params: params, Language: string(language), Name: valueOf(request.Body.Name),
		Enabled: valueOf(request.Body.Enabled), IdempotencyKey: key,
	})
	if err != nil {
		return nil, creationRefusal(err)
	}
	body, err := workflowBodyOf(res.GetWorkflow())
	if err != nil {
		return nil, err
	}
	id := requestid.FromContext(ctx)
	// Relative to /v1/store/templates/{slug}/install, so it holds behind any prefix.
	headers := InstallTemplate201ResponseHeaders{XRequestID: &id, Location: "../../../workflows/" + res.GetWorkflow().GetId()}
	return InstallTemplate201JSONResponse{Body: body, Headers: headers}, nil
}

func templateBody(t *workflowv1.Template) (Template, error) {
	updated, err := time.Parse(time.DateOnly, t.GetUpdatedOn())
	if err != nil {
		return Template{}, fmt.Errorf("template %q: %w", t.GetSlug(), err)
	}
	return Template{
		Slug: t.GetSlug(), Name: localizedText(t.GetName()), Summary: localizedText(t.GetSummary()),
		Category: t.GetCategory(), Color: TemplateColor(t.GetColor()), Featured: t.GetFeatured(),
		ServiceIds: append([]CatalogId{}, t.GetProviderIds()...), Version: int(t.GetVersion()), UpdatedOn: openapitypes.Date{Time: updated},
	}, nil
}

func templateDetailBody(res *workflowv1.GetTemplateResponse) (TemplateDetail, error) {
	template, err := templateBody(res.GetTemplate())
	if err != nil {
		return TemplateDetail{}, err
	}
	services, err := requiredServices(res.GetServices())
	if err != nil {
		return TemplateDetail{}, err
	}
	body := TemplateDetail{
		Template: template, Description: localizedText(res.GetDescription()),
		RequiredServices: services, Steps: []TemplateStep{}, Settings: []TemplateSetting{},
	}
	for _, s := range res.GetSteps() {
		kind, ok := keyOf(nodeKinds, s.GetKind())
		if !ok {
			return TemplateDetail{}, fmt.Errorf("template %q: step %q of unknown kind %v", template.Slug, s.GetNodeId(), s.GetKind())
		}
		step := TemplateStep{NodeId: s.GetNodeId(), Kind: TemplateStepKind(kind), Title: localizedText(s.GetTitle())}
		if service := s.GetProviderId(); service != "" {
			step.ServiceId = &service
		}
		if component := s.GetComponentId(); component != "" {
			step.ComponentId = &component
		}
		body.Steps = append(body.Steps, step)
	}
	for _, s := range res.GetSettings() {
		setting := TemplateSetting{
			NodeId: s.GetSetting().GetNodeId(), Param: s.GetSetting().GetParam(),
			Label: localizedText(s.GetSetting().GetLabel()), Required: s.GetSetting().GetRequired(),
		}
		if suggestion := s.GetSuggestion(); suggestion != nil {
			text := localizedText(suggestion)
			setting.Suggestion = &text
		}
		if example := s.GetExample(); example != "" {
			setting.Example = &example
		}
		body.Settings = append(body.Settings, setting)
	}
	return body, nil
}
