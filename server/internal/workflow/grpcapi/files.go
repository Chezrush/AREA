package grpcapi

import (
	"context"
	"errors"

	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/workflow/app/portable"
)

// FileServer implements WorkflowFileService.
type FileServer struct {
	workflowv1.UnimplementedWorkflowFileServiceServer
	files *portable.Service
	// errors answers and logs the errors like the other methods of workflow.
	errors *Server
}

// NewFileServer returns the server of the workflow files, next to the one of the
// workflows.
func NewFileServer(files *portable.Service, workflows *Server) *FileServer {
	return &FileServer{files: files, errors: workflows}
}

// Export implements WorkflowFileService.
func (s *FileServer) Export(ctx context.Context, req *workflowv1.ExportRequest) (*workflowv1.ExportResponse, error) {
	user, id, err := callerAndWorkflow(ctx, req.GetWorkflowId())
	if err != nil {
		return nil, s.errors.fail(ctx, err)
	}
	file, err := s.files.Export(ctx, user, id)
	if err != nil {
		return nil, s.errors.fail(ctx, err)
	}
	return &workflowv1.ExportResponse{Content: file.Content, FileName: file.Name}, nil
}

// Import implements WorkflowFileService.
func (s *FileServer) Import(ctx context.Context, req *workflowv1.ImportRequest) (*workflowv1.ImportResponse, error) {
	user, err := caller(ctx)
	if err != nil {
		return nil, s.errors.fail(ctx, err)
	}
	order := portable.Order{
		Values: settingValues(req.GetParams()), Name: req.GetName(), Enabled: req.GetEnabled(), Key: req.GetIdempotencyKey(),
	}
	if req.GetDryRun() {
		preview, err := s.files.PreviewImport(ctx, req.GetContent(), order)
		if err != nil {
			return nil, s.errors.fail(ctx, err)
		}
		return &workflowv1.ImportResponse{Result: &workflowv1.ImportResponse_Preview{Preview: &workflowv1.ImportPreview{
			Name: preview.Name, Description: preview.Description,
			Services: servicesProto(preview.Services), Settings: settingsProto(preview.Settings),
			PersonalParams: filledProto(preview.Filled),
		}}}, nil
	}
	w, err := s.files.Import(ctx, user, req.GetContent(), order)
	if err != nil {
		return nil, s.errors.failCreation(ctx, err)
	}
	return &workflowv1.ImportResponse{Result: &workflowv1.ImportResponse_Workflow{Workflow: workflowProto(w)}}, nil
}

func settingValues(params map[string]*structpb.Struct) map[string]map[string]any {
	values := make(map[string]map[string]any, len(params))
	for node, given := range params {
		values[node] = given.AsMap()
	}
	return values
}

var serviceStates = map[portable.State]workflowv1.ServiceState{
	portable.StateMissing:     workflowv1.ServiceState_SERVICE_STATE_MISSING,
	portable.StateNeedsReauth: workflowv1.ServiceState_SERVICE_STATE_NEEDS_REAUTH,
	portable.StateConnected:   workflowv1.ServiceState_SERVICE_STATE_CONNECTED,
	portable.StateNotNeeded:   workflowv1.ServiceState_SERVICE_STATE_NOT_NEEDED,
}

func servicesProto(needs []portable.Requirement) []*workflowv1.ServiceRequirement {
	converted := make([]*workflowv1.ServiceRequirement, len(needs))
	for i, n := range needs {
		converted[i] = &workflowv1.ServiceRequirement{ProviderId: n.ServiceID, State: serviceStates[n.State], AccountLabel: n.AccountLabel}
	}
	return converted
}

func settingsProto(settings []portable.Setting) []*workflowv1.WorkflowSetting {
	converted := make([]*workflowv1.WorkflowSetting, len(settings))
	for i, s := range settings {
		converted[i] = &workflowv1.WorkflowSetting{NodeId: s.NodeID, Param: s.Param, Label: textProto(s.Label), Required: s.Required}
	}
	return converted
}

func filledProto(filled []portable.Filled) []*workflowv1.FilledParam {
	converted := make([]*workflowv1.FilledParam, len(filled))
	for i, f := range filled {
		converted[i] = &workflowv1.FilledParam{NodeId: f.NodeID, Param: f.Param, Label: textProto(f.Label), Value: f.Value}
	}
	return converted
}

func textProto(t portable.Text) *workflowv1.WorkflowText {
	return &workflowv1.WorkflowText{En: t.En, Fr: t.Fr}
}

// failCreation is fail, with the services to connect in a MissingServices detail:
// the common details have no place for them.
func (s *Server) failCreation(ctx context.Context, err error) error {
	answer := s.fail(ctx, err)
	missing := &workflowv1.MissingServices{}
	if refused, ok := errors.AsType[*apperr.Error](err); ok {
		for _, f := range refused.Fields {
			if f.ServiceID != "" {
				missing.Services = append(missing.Services, &workflowv1.MissingService{
					ProviderId: f.ServiceID,
					Violation:  &workflowv1.Violation{Field: f.Pointer, Code: string(f.Code), Message: f.Message, NodeId: f.NodeID},
				})
			}
		}
	}
	if len(missing.GetServices()) == 0 {
		return answer
	}
	if detailed, err := status.Convert(answer).WithDetails(missing); err == nil {
		return detailed.Err()
	}
	return answer
}
