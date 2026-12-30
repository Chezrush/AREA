package grpcapi

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
	"uuid"

	"google.golang.org/protobuf/types/known/timestamppb"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	"github.com/Chezrush/AREA/server/internal/engine/runs"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

var runGroups = map[enginev1.RunGroup]runs.Group{
	enginev1.RunGroup_RUN_GROUP_UNSPECIFIED: runs.Everything,
	enginev1.RunGroup_RUN_GROUP_ATTENTION:   runs.Attention,
	enginev1.RunGroup_RUN_GROUP_REVIEW:      runs.Review,
}

// ListRuns lists the caller's runs, newest first.
func (s *Server) ListRuns(ctx context.Context, req *enginev1.ListRunsRequest) (*enginev1.ListRunsResponse, error) {
	user, err := caller(ctx)
	if err != nil {
		return nil, err
	}
	f, err := filter(req)
	if err != nil {
		return nil, apiError(apperr.RequestInvalid, err.Error())
	}

	list, next, err := s.runs.List(ctx, user, f)
	switch {
	case errors.Is(err, runs.ErrInvalidCursor):
		return nil, apiError(apperr.RequestInvalid, "cursor is invalid")
	case err != nil:
		return nil, s.unselected(ctx, "list", err)
	}
	resp := &enginev1.ListRunsResponse{Runs: make([]*enginev1.Run, len(list)), NextCursor: next}
	for i, r := range list {
		if resp.Runs[i], err = runProto(r); err != nil {
			return nil, s.unreadable(ctx, r.ID, err)
		}
		// GetRun gives them: see the proto.
		resp.Runs[i].TriggerOutputs = nil
	}
	return resp, nil
}

// CountRuns counts the caller's runs by status and by group.
func (s *Server) CountRuns(ctx context.Context, req *enginev1.CountRunsRequest) (*enginev1.CountRunsResponse, error) {
	user, err := caller(ctx)
	if err != nil {
		return nil, err
	}
	selected, err := selection(req)
	if err != nil {
		return nil, apiError(apperr.RequestInvalid, err.Error())
	}
	c, err := s.runs.Count(ctx, user, selected)
	if err != nil {
		return nil, s.unselected(ctx, "count", err)
	}
	return &enginev1.CountRunsResponse{
		Total: c.Total, Queued: c.Queued, Running: c.Running, Retrying: c.Retrying, Suspended: c.Suspended,
		Succeeded: c.Succeeded, Failed: c.Failed, Rejected: c.Rejected, Expired: c.Expired,
		Attention: c.Attention, Review: c.Review,
	}, nil
}

// unselected is the answer when the runs of a selection cannot be read.
func (s *Server) unselected(ctx context.Context, operation string, err error) error {
	if period, ok := errors.AsType[*runs.PeriodError](err); ok {
		return invalidPeriod(period)
	}
	s.logger.ErrorContext(ctx, "reading runs failed", slog.String("operation", operation), slog.Any("error", err))
	return apiError(apperr.EngineUnavailable, "runs not read, retry later")
}

func invalidPeriod(period *runs.PeriodError) error {
	return apperr.ToGRPC(errorDomain, apperr.Invalid(apperr.Field{
		Pointer: "/" + period.Field, Code: apperr.ValidationInvalid, Message: period.Message,
	}))
}

func filter(req *enginev1.ListRunsRequest) (f runs.Filter, err error) {
	if f.Selection, err = selection(req); err != nil {
		return f, err
	}
	f.Cursor = req.GetCursor()
	if f.Limit, err = pageLimit(req.GetLimit()); err != nil {
		return f, err
	}
	for _, wanted := range req.GetStatuses() {
		name := ""
		for n, status := range runStatuses {
			if status == wanted {
				name = n
			}
		}
		if name == "" {
			return f, errors.New("statuses has an unknown value")
		}
		f.Statuses = append(f.Statuses, name)
	}
	group, ok := runGroups[req.GetGroup()]
	if !ok {
		return f, errors.New("group is unknown")
	}
	f.Group = group
	return f, nil
}

// pageLimit is the size of the page asked for, the default one for 0.
func pageLimit(asked int32) (int, error) {
	switch limit := int(asked); {
	case limit == 0:
		return runs.DefaultLimit, nil
	case limit < 1 || limit > runs.MaxLimit:
		return 0, errors.New("limit must be between 1 and 100")
	default:
		return limit, nil
	}
}

// selector is what ListRunsRequest and CountRunsRequest have in common.
type selector interface {
	GetWorkflowId() string
	GetWorkflowIds() []string
	GetFrom() *timestamppb.Timestamp
	GetTo() *timestamppb.Timestamp
}

func selection(req selector) (selected runs.Selection, err error) {
	if id := req.GetWorkflowId(); id != "" {
		if selected.WorkflowID, err = uuid.Parse(id); err != nil {
			return selected, errors.New("workflow_id is not a UUID")
		}
	}
	if len(req.GetWorkflowIds()) > runs.MaxWorkflows {
		return selected, fmt.Errorf("workflow_ids has more than %d entries", runs.MaxWorkflows)
	}
	for _, value := range req.GetWorkflowIds() {
		id, err := uuid.Parse(value)
		if err != nil {
			return selected, errors.New("workflow_ids has an entry that is not a UUID")
		}
		selected.WorkflowIDs = append(selected.WorkflowIDs, id)
	}
	selected.From, selected.To = moment(req.GetFrom()), moment(req.GetTo())
	return selected, nil
}

func moment(t *timestamppb.Timestamp) time.Time {
	if t == nil {
		return time.Time{}
	}
	return t.AsTime()
}
