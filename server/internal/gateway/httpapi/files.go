package httpapi

import (
	"context"
	"fmt"
	"mime"
	"net/http"
	"uuid"

	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

// WorkflowFiles is what the gateway asks workflow about the workflow files.
type WorkflowFiles interface {
	Export(ctx context.Context, in *workflowv1.ExportRequest, opts ...grpc.CallOption) (*workflowv1.ExportResponse, error)
	Import(ctx context.Context, in *workflowv1.ImportRequest, opts ...grpc.CallOption) (*workflowv1.ImportResponse, error)
}

// WithFiles gives the server the client of the workflow files. Call it before serving.
func (s *Server) WithFiles(files WorkflowFiles) *Server {
	s.files = files
	return s
}

// ExportWorkflow implements GET /v1/workflows/{workflowId}/export.
func (s *Server) ExportWorkflow(ctx context.Context, request ExportWorkflowRequestObject) (ExportWorkflowResponseObject, error) {
	ctx, cancel := context.WithTimeout(ctx, s.workflowTimeout)
	defer cancel()
	res, err := s.files.Export(ctx, &workflowv1.ExportRequest{WorkflowId: uuid.UUID(request.WorkflowId).String()})
	if err != nil {
		return nil, err
	}
	return exportedFile{
		content: res.GetContent(),
		// A name outside ASCII is written as RFC 2231 says.
		disposition: mime.FormatMediaType("attachment", map[string]string{"filename": res.GetFileName()}),
		requestID:   requestid.FromContext(ctx),
	}, nil
}

// exportedFile sends the bytes of workflow untouched: the generated response
// would encode them again.
type exportedFile struct {
	content                []byte
	disposition, requestID string
}

// VisitExportWorkflowResponse implements ExportWorkflowResponseObject.
func (f exportedFile) VisitExportWorkflowResponse(w http.ResponseWriter) error {
	w.Header().Set("Content-Type", "application/vnd.area.workflow+json")
	w.Header().Set("Content-Disposition", f.disposition)
	w.Header().Set("X-Request-ID", f.requestID)
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(f.content); err != nil {
		return fmt.Errorf("send a workflow file: %w", err)
	}
	return nil
}

// ImportWorkflow implements POST /v1/workflows/import.
func (s *Server) ImportWorkflow(ctx context.Context, request ImportWorkflowRequestObject) (ImportWorkflowResponseObject, error) {
	params, err := settingsProto(request.Body.Params)
	if err != nil {
		return nil, err
	}
	key, err := idempotencyKey(request.Params.IdempotencyKey)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, s.workflowTimeout)
	defer cancel()
	res, err := s.files.Import(ctx, &workflowv1.ImportRequest{
		Content: request.Body.File, Params: params, Name: valueOf(request.Body.Name),
		Enabled: valueOf(request.Body.Enabled), DryRun: valueOf(request.Body.DryRun), IdempotencyKey: key,
	})
	if err != nil {
		return nil, creationRefusal(err)
	}
	id := requestid.FromContext(ctx)
	if preview := res.GetPreview(); preview != nil {
		body, err := previewBody(preview)
		if err != nil {
			return nil, err
		}
		return ImportWorkflow200JSONResponse{Body: body, Headers: ImportWorkflow200ResponseHeaders{XRequestID: &id}}, nil
	}
	body, err := workflowBodyOf(res.GetWorkflow())
	if err != nil {
		return nil, err
	}
	// Relative to /v1/workflows/import, so it holds behind any prefix.
	headers := ImportWorkflow201ResponseHeaders{XRequestID: &id, Location: res.GetWorkflow().GetId()}
	return ImportWorkflow201JSONResponse{Body: body, Headers: headers}, nil
}

func valueOf[T any](given *T) T {
	if given == nil {
		var none T
		return none
	}
	return *given
}

// maxSettingsBytes keeps a request below gRPC's default message limit of 4 MiB with a
// file of 1 MiB: small JSON values grow once encoded.
const maxSettingsBytes = 2 << 20

func settingsProto(given *SettingValues) (map[string]*structpb.Struct, error) {
	converted := map[string]*structpb.Struct{}
	size := 0
	for node, values := range valueOf(given) {
		params, err := structpb.NewStruct(values)
		if err != nil {
			return nil, apperr.Wrap(apperr.RequestInvalid, err, "The settings cannot be read.")
		}
		if size += proto.Size(params); size > maxSettingsBytes {
			return nil, apperr.New(apperr.RequestInvalid, "The settings are too large.")
		}
		converted[node] = params
	}
	return converted, nil
}

// creationRefusal names the services to connect, or the node of each invalid field.
func creationRefusal(err error) error {
	for _, detail := range status.Convert(err).Details() {
		missing, ok := detail.(*workflowv1.MissingServices)
		if !ok {
			continue
		}
		refused := *apperr.From(err)
		refused.Fields = nil
		for _, m := range missing.GetServices() {
			v := m.GetViolation()
			refused.Fields = append(refused.Fields, apperr.Field{
				Pointer: v.GetField(), Code: apperr.Code(v.GetCode()), Message: v.GetMessage(), NodeID: v.GetNodeId(), ServiceID: m.GetProviderId(),
			})
		}
		return &refused
	}
	return graphRefusal(err)
}

var serviceStates = map[RequiredServiceState]workflowv1.ServiceState{
	RequiredServiceStateConnected:   workflowv1.ServiceState_SERVICE_STATE_CONNECTED,
	RequiredServiceStateNeedsReauth: workflowv1.ServiceState_SERVICE_STATE_NEEDS_REAUTH,
	RequiredServiceStateMissing:     workflowv1.ServiceState_SERVICE_STATE_MISSING,
	RequiredServiceStateNotNeeded:   workflowv1.ServiceState_SERVICE_STATE_NOT_NEEDED,
}

func previewBody(preview *workflowv1.ImportPreview) (ImportPreview, error) {
	services, err := requiredServices(preview.GetServices())
	if err != nil {
		return ImportPreview{}, err
	}
	body := ImportPreview{Name: preview.GetName(), RequiredServices: services, Settings: []WorkflowSetting{}, PersonalParams: []FilledParam{}}
	if description := preview.GetDescription(); description != "" {
		body.Description = &description
	}
	for _, s := range preview.GetSettings() {
		body.Settings = append(body.Settings, WorkflowSetting{
			NodeId: s.GetNodeId(), Param: s.GetParam(), Label: localizedText(s.GetLabel()), Required: s.GetRequired(),
		})
	}
	for _, p := range preview.GetPersonalParams() {
		body.PersonalParams = append(body.PersonalParams, FilledParam{
			NodeId: p.GetNodeId(), Param: p.GetParam(), Label: localizedText(p.GetLabel()), Value: p.GetValue(),
		})
	}
	return body, nil
}

func requiredServices(from []*workflowv1.ServiceRequirement) ([]RequiredService, error) {
	services := []RequiredService{}
	for _, s := range from {
		state, ok := keyOf(serviceStates, s.GetState())
		if !ok {
			return nil, fmt.Errorf("service %q in the unknown state %v", s.GetProviderId(), s.GetState())
		}
		service := RequiredService{ServiceId: s.GetProviderId(), State: state}
		if label := s.GetAccountLabel(); label != "" {
			service.AccountLabel = &label
		}
		services = append(services, service)
	}
	return services, nil
}
