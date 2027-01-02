package grpcapi

import (
	"context"
	"strings"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/workflow/app/portable"
)

// TemplateServer implements TemplateService.
type TemplateServer struct {
	workflowv1.UnimplementedTemplateServiceServer
	templates *portable.Templates
	// errors answers and logs the errors like the other methods of workflow.
	errors *Server
}

// NewTemplateServer returns the server of the Store, next to the one of the workflows.
func NewTemplateServer(templates *portable.Templates, workflows *Server) *TemplateServer {
	return &TemplateServer{templates: templates, errors: workflows}
}

// ListTemplates implements TemplateService.
func (s *TemplateServer) ListTemplates(ctx context.Context, req *workflowv1.ListTemplatesRequest) (*workflowv1.ListTemplatesResponse, error) {
	page, err := s.templates.List(ctx, portable.Search{
		Text: req.GetText(), Category: req.GetCategory(), ServiceID: req.GetProviderId(), Limit: int(req.GetLimit()), Cursor: req.GetCursor(),
	})
	if err != nil {
		return nil, s.errors.fail(ctx, err)
	}
	response := &workflowv1.ListTemplatesResponse{
		NextCursor: page.Next, Total: int32(page.Total), //nolint:gosec // G115: the number of files of the repository
	}
	for _, c := range page.Cards {
		response.Templates = append(response.Templates, templateProto(c))
	}
	return response, nil
}

// GetTemplate implements TemplateService.
func (s *TemplateServer) GetTemplate(ctx context.Context, req *workflowv1.GetTemplateRequest) (*workflowv1.GetTemplateResponse, error) {
	detail, err := s.templates.Get(ctx, req.GetSlug())
	if err != nil {
		return nil, s.errors.fail(ctx, err)
	}
	response := &workflowv1.GetTemplateResponse{
		Template: templateProto(detail.Card), Description: textProto(detail.Description), Services: servicesProto(detail.Needs),
	}
	for _, step := range detail.Steps {
		response.Steps = append(response.Steps, &workflowv1.TemplateStep{
			NodeId: step.NodeID, Kind: workflowv1.NodeKind(workflowv1.NodeKind_value["NODE_KIND_"+strings.ToUpper(step.Kind)]),
			ProviderId: step.ServiceID, ComponentId: step.ComponentID, Title: textProto(step.Title),
		})
	}
	for _, setting := range detail.Settings {
		converted := &workflowv1.TemplateSetting{Setting: settingsProto([]portable.Setting{setting.Setting})[0], Example: setting.Example}
		if setting.Suggestion != (portable.Text{}) {
			converted.Suggestion = textProto(setting.Suggestion)
		}
		response.Settings = append(response.Settings, converted)
	}
	return response, nil
}

// GetTemplateCard implements TemplateService.
func (s *TemplateServer) GetTemplateCard(ctx context.Context, req *workflowv1.GetTemplateCardRequest) (*workflowv1.GetTemplateCardResponse, error) {
	card, err := s.templates.Card(ctx, req.GetSlug())
	if err != nil {
		return nil, s.errors.fail(ctx, err)
	}
	return &workflowv1.GetTemplateCardResponse{Template: templateProto(card)}, nil
}

// InstallTemplate implements TemplateService.
func (s *TemplateServer) InstallTemplate(ctx context.Context, req *workflowv1.InstallTemplateRequest) (*workflowv1.InstallTemplateResponse, error) {
	user, err := caller(ctx)
	if err != nil {
		return nil, s.errors.fail(ctx, err)
	}
	w, err := s.templates.Install(ctx, user, req.GetSlug(), req.GetLanguage(), portable.Order{
		Values: settingValues(req.GetParams()), Name: req.GetName(), Enabled: req.GetEnabled(), Key: req.GetIdempotencyKey(),
	})
	if err != nil {
		return nil, s.errors.failCreation(ctx, err)
	}
	return &workflowv1.InstallTemplateResponse{Workflow: workflowProto(w)}, nil
}

func templateProto(c portable.Card) *workflowv1.Template {
	return &workflowv1.Template{
		Slug: c.Slug, Name: textProto(c.Name), Summary: textProto(c.Summary), Category: c.Category, Color: c.Color, Featured: c.Featured,
		ProviderIds: c.Services, Version: int32(c.Version), UpdatedOn: c.UpdatedAt, //nolint:gosec // G115: a number written in a file of the repository
	}
}
