package grpcapi

import (
	"context"
	"errors"
	"log/slog"
	"uuid"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	"github.com/Chezrush/AREA/server/internal/engine/runs"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// GetRunStats counts the caller's runs over a period.
func (s *Server) GetRunStats(ctx context.Context, req *enginev1.GetRunStatsRequest) (*enginev1.GetRunStatsResponse, error) {
	user, err := caller(ctx)
	if err != nil {
		return nil, err
	}
	f := runs.StatsFilter{From: req.GetFrom(), To: req.GetTo()}
	if id := req.GetWorkflowId(); id != "" {
		if f.WorkflowID, err = uuid.Parse(id); err != nil {
			return nil, apiError(apperr.RequestInvalid, "workflow_id is not a UUID")
		}
	}

	stats, err := s.runs.Stats(ctx, user, f)
	var period *runs.PeriodError
	switch {
	case errors.As(err, &period):
		return nil, apperr.ToGRPC(errorDomain, apperr.Invalid(apperr.Field{
			Pointer: "/" + period.Field, Code: apperr.ValidationInvalid, Message: period.Message,
		}))
	case err != nil:
		s.logger.ErrorContext(ctx, "count runs failed", slog.Any("error", err))
		return nil, apiError(apperr.EngineUnavailable, "statistics not read, retry later")
	}

	resp := &enginev1.GetRunStatsResponse{
		From: stats.From, To: stats.To, Counts: countsProto(stats.Counts), FailureRate: stats.FailureRate,
		LongestSeconds: stats.LongestSeconds,
	}
	for _, d := range stats.Days {
		resp.Days = append(resp.Days, &enginev1.DayStats{
			Date: d.Date, Counts: countsProto(d.Counts), P50Seconds: d.P50Seconds, P95Seconds: d.P95Seconds,
		})
	}
	for _, f := range stats.Failing {
		resp.FailingWorkflows = append(resp.FailingWorkflows, &enginev1.WorkflowFailures{
			WorkflowId: f.WorkflowID.String(), Failed: f.Failed, Finished: f.Finished,
		})
	}
	return resp, nil
}

func countsProto(c runs.Counts) *enginev1.RunCounts {
	return &enginev1.RunCounts{Total: c.Total, Succeeded: c.Succeeded, Failed: c.Failed, Rejected: c.Rejected, Expired: c.Expired}
}
