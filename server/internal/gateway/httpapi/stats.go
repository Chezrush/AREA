package httpapi

import (
	"context"
	"fmt"
	"time"
	"uuid"

	openapi_types "github.com/oapi-codegen/runtime/types"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

// GetRunStats implements GET /v1/stats. engine counts the runs; workflow names
// those that fail.
func (s *Server) GetRunStats(ctx context.Context, request GetRunStatsRequestObject) (GetRunStatsResponseObject, error) {
	ctx, cancel := context.WithTimeout(ctx, s.runsTimeout)
	defer cancel()
	ask := &enginev1.GetRunStatsRequest{From: dayParam(request.Params.From), To: dayParam(request.Params.To)}
	if id := request.Params.WorkflowId; id != nil {
		ask.WorkflowId = uuid.UUID(*id).String()
		// engine counts nothing for a workflow that is not the caller's: the
		// 404 comes from workflow.
		if _, err := s.workflows.Get(ctx, &workflowv1.GetRequest{WorkflowId: ask.WorkflowId}); err != nil {
			return nil, err
		}
	}
	res, err := s.runs.GetRunStats(ctx, ask)
	if err != nil {
		return nil, err
	}
	body, err := statsBody(res)
	if err != nil {
		return nil, err
	}
	for i, f := range res.GetFailingWorkflows() {
		current, err := s.workflows.Get(ctx, &workflowv1.GetRequest{WorkflowId: f.GetWorkflowId()})
		switch {
		// Its runs outlive a deleted workflow: they stay counted, without a name.
		case err != nil && apperr.From(err).Code == apperr.WorkflowNotFound:
		case err != nil:
			return nil, err
		default:
			name := current.GetWorkflow().GetName()
			body.FailingWorkflows[i].Name = &name
		}
	}
	id := requestid.FromContext(ctx)
	return GetRunStats200JSONResponse{Body: body, Headers: GetRunStats200ResponseHeaders{XRequestID: &id}}, nil
}

// statsBody is the statistics without the names of the workflows.
func statsBody(res *enginev1.GetRunStatsResponse) (RunStats, error) {
	from, err := day(res.GetFrom())
	if err != nil {
		return RunStats{}, err
	}
	to, err := day(res.GetTo())
	if err != nil {
		return RunStats{}, err
	}
	c := res.GetCounts()
	body := RunStats{
		From: from, To: to,
		Total: int(c.GetTotal()), Succeeded: int(c.GetSucceeded()), Failed: int(c.GetFailed()),
		Rejected: int(c.GetRejected()), Expired: int(c.GetExpired()),
		FailureRate:    optionalNumber(res.FailureRate),
		LongestSeconds: optionalNumber(res.LongestSeconds),
		Days:           []RunStatsDay{}, FailingWorkflows: []FailingWorkflow{},
	}
	for _, d := range res.GetDays() {
		date, err := day(d.GetDate())
		if err != nil {
			return RunStats{}, err
		}
		c := d.GetCounts()
		body.Days = append(body.Days, RunStatsDay{
			Date: date, Total: int(c.GetTotal()), Succeeded: int(c.GetSucceeded()), Failed: int(c.GetFailed()),
			Rejected: int(c.GetRejected()), Expired: int(c.GetExpired()),
			P50Seconds: optionalNumber(d.P50Seconds), P95Seconds: optionalNumber(d.P95Seconds),
		})
	}
	for _, f := range res.GetFailingWorkflows() {
		id, err := uuid.Parse(f.GetWorkflowId())
		if err != nil {
			return RunStats{}, fmt.Errorf("engine sent the workflow id %q: %w", f.GetWorkflowId(), err)
		}
		body.FailingWorkflows = append(body.FailingWorkflows, FailingWorkflow{
			WorkflowId: [16]byte(id), Failed: int(f.GetFailed()), Finished: int(f.GetFinished()),
		})
	}
	return body, nil
}

func dayParam(d *openapi_types.Date) string {
	if d == nil {
		return ""
	}
	return d.Format(time.DateOnly)
}

func day(value string) (openapi_types.Date, error) {
	t, err := time.Parse(time.DateOnly, value)
	if err != nil {
		return openapi_types.Date{}, fmt.Errorf("engine sent the day %q: %w", value, err)
	}
	return openapi_types.Date{Time: t}, nil
}

func optionalNumber(v *float64) *float32 {
	if v == nil {
		return nil
	}
	n := float32(*v)
	return &n
}
