package grpcapi

import (
	"context"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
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
