package grpcapi

import (
	"context"
	"log/slog"
	"uuid"

	"google.golang.org/protobuf/types/known/timestamppb"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	"github.com/Chezrush/AREA/server/internal/engine/runs"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// LatestRuns returns the newest run of each workflow of a user. It is
// anonymous: workflow names the user itself.
func (s *Server) LatestRuns(ctx context.Context, req *enginev1.LatestRunsRequest) (*enginev1.LatestRunsResponse, error) {
	user, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, apiError(apperr.RequestInvalid, "user_id is not a UUID")
	}
	if len(req.GetWorkflowIds()) > runs.MaxLatest {
		return nil, apiError(apperr.RequestInvalid, "at most 1000 workflows are read at once")
	}
	ids := make([]uuid.UUID, len(req.GetWorkflowIds()))
	for i, id := range req.GetWorkflowIds() {
		if ids[i], err = uuid.Parse(id); err != nil {
			return nil, apiError(apperr.RequestInvalid, "workflow_ids holds a value that is not a UUID")
		}
	}
	latest, err := s.runs.Latest(ctx, user, ids)
	if err != nil {
		s.logger.ErrorContext(ctx, "latest runs failed", slog.Any("error", err))
		return nil, apiError(apperr.EngineUnavailable, "runs not read, retry later")
	}
	resp := &enginev1.LatestRunsResponse{}
	for _, r := range latest {
		resp.Runs = append(resp.Runs, &enginev1.LatestRun{
			WorkflowId: r.WorkflowID.String(), RunId: r.ID.String(), WorkflowVersionId: r.WorkflowVersionID.String(),
			Status: runStatuses[r.Status], CreatedAt: timestamppb.New(r.CreatedAt), NodeId: r.NodeID,
		})
	}
	return resp, nil
}
