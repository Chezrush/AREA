package httpapi

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
	"uuid"

	"google.golang.org/protobuf/types/known/structpb"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/gateway/ratelimit"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/authtoken"
	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

// UserLimit bounds what one signed-in user asks for during a window.
type UserLimit struct {
	PerUser int
	Window  time.Duration
}

// StartRun implements POST /v1/workflows/{workflowId}/runs. workflow says whether
// it can run and which version, then engine queues the run.
func (s *Server) StartRun(ctx context.Context, request StartRunRequestObject) (StartRunResponseObject, error) {
	if err := s.auth.allowRun(ctx); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, s.workflowTimeout)
	defer cancel()
	values := &structpb.Struct{}
	if request.Body != nil && request.Body.TriggerValues != nil {
		var err error
		if values, err = structpb.NewStruct(*request.Body.TriggerValues); err != nil {
			return nil, apperr.New(apperr.RequestInvalid, "A trigger value is unreadable.")
		}
	}
	workflowID := uuid.UUID(request.WorkflowId).String()
	ready, err := s.workflows.PrepareRun(ctx, &workflowv1.PrepareRunRequest{WorkflowId: workflowID, TriggerValues: values})
	if err != nil {
		return nil, err
	}
	started, err := s.runs.StartRun(ctx, &enginev1.StartRunRequest{
		WorkflowId: workflowID, WorkflowVersionId: ready.GetWorkflowVersionId(), TriggerOutputs: values,
	})
	if err != nil {
		return nil, err
	}
	runID, err := uuid.Parse(started.GetRunId())
	if err != nil {
		return nil, fmt.Errorf("engine sent the run id %q: %w", started.GetRunId(), err)
	}
	id := requestid.FromContext(ctx)
	return StartRun202JSONResponse{
		Body: RunStarted{RunId: [16]byte(runID)},
		// Relative to /v1/workflows/{workflowId}/runs, so it holds behind any prefix.
		Headers: StartRun202ResponseHeaders{XRequestID: &id, Location: "../../runs/" + runID.String()},
	}, nil
}

// allowRun counts a run that the caller starts, or refuses it with
// run.rate_limited. Like a login, it goes through when the counters cannot be
// reached.
func (l AuthLimits) allowRun(ctx context.Context) error {
	user, _ := authtoken.User(ctx)
	wait, err := l.Limiter.Take(ctx, ratelimit.Rule{Key: "ratelimit:run:user:" + user, Limit: l.Runs.PerUser, Window: l.Runs.Window})
	if err != nil {
		if errors.Is(ctx.Err(), context.Canceled) {
			return ctx.Err()
		}
		l.Logger.ErrorContext(ctx, "rate limit not enforced", slog.String("operation", "run"), slog.Any("error", err))
		return nil
	}
	if wait > 0 {
		refused := apperr.New(apperr.RunRateLimited, "Too many runs started, try again later.")
		refused.RetryAfter = wait
		return refused
	}
	return nil
}
