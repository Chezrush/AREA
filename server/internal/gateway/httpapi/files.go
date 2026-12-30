package httpapi

import (
	"context"
	"fmt"
	"mime"
	"net/http"
	"uuid"

	"google.golang.org/grpc"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

// WorkflowFiles is what the gateway asks workflow about the exported files.
type WorkflowFiles interface {
	Export(ctx context.Context, in *workflowv1.ExportRequest, opts ...grpc.CallOption) (*workflowv1.ExportResponse, error)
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
