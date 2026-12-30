package grpcapi

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"unicode/utf8"
	"uuid"

	"google.golang.org/protobuf/types/known/structpb"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	"github.com/Chezrush/AREA/server/internal/engine/ingest"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// maxKeyLength is that of the Idempotency-Key header in the contract.
const maxKeyLength = 255

// checkKey refuses a key that cannot be stored: PostgreSQL has no null character.
func checkKey(key string) error {
	if utf8.RuneCountInString(key) > maxKeyLength || strings.ContainsRune(key, 0) {
		return apiError(apperr.RequestInvalid, "the idempotency key is at most 255 characters, without a null one")
	}
	return nil
}

// StartRun starts a run of the caller on demand.
func (s *Server) StartRun(ctx context.Context, req *enginev1.StartRunRequest) (*enginev1.StartRunResponse, error) {
	demand, err := demandOf(ctx, req)
	if err != nil {
		return nil, err
	}
	if demand.WorkflowVersionID, err = uuid.Parse(req.GetWorkflowVersionId()); err != nil {
		return nil, apiError(apperr.RequestInvalid, "workflow_version_id is not a UUID")
	}
	if demand.TriggerNodeID = req.GetTriggerNodeId(); demand.TriggerNodeID == "" {
		return nil, apiError(apperr.RequestInvalid, "trigger_node_id is required")
	}
	id, err := s.ingest.Start(ctx, demand)
	if errors.Is(err, ingest.ErrHookNotFound) {
		return nil, apiError(apperr.WorkflowNotFound, "no such workflow, or its last change never reached engine: save it again")
	}
	if err != nil {
		return nil, s.startError(ctx, demand, err)
	}
	return &enginev1.StartRunResponse{RunId: id.String()}, nil
}

// FindStartedRun returns the run that the caller already started with a key.
func (s *Server) FindStartedRun(ctx context.Context, req *enginev1.FindStartedRunRequest) (*enginev1.FindStartedRunResponse, error) {
	demand, err := demandOf(ctx, req)
	if err != nil {
		return nil, err
	}
	if demand.Key == "" {
		return nil, apiError(apperr.RequestInvalid, "idempotency_key is required")
	}
	id, found, err := s.ingest.Started(ctx, demand)
	if err != nil {
		return nil, s.startError(ctx, demand, err)
	}
	if !found {
		return &enginev1.FindStartedRunResponse{}, nil
	}
	return &enginev1.FindStartedRunResponse{RunId: id.String()}, nil
}

// startRequest is what both requests carry.
type startRequest interface {
	GetWorkflowId() string
	GetTriggerOutputs() *structpb.Struct
	GetIdempotencyKey() string
}

func demandOf(ctx context.Context, req startRequest) (ingest.Demand, error) {
	user, err := caller(ctx)
	if err != nil {
		return ingest.Demand{}, err
	}
	if err := checkKey(req.GetIdempotencyKey()); err != nil {
		return ingest.Demand{}, err
	}
	workflow, err := uuid.Parse(req.GetWorkflowId())
	if err != nil {
		return ingest.Demand{}, apiError(apperr.RequestInvalid, "workflow_id is not a UUID")
	}
	return ingest.Demand{UserID: user, WorkflowID: workflow, Outputs: req.GetTriggerOutputs().AsMap(), Key: req.GetIdempotencyKey()}, nil
}

func (s *Server) startError(ctx context.Context, d ingest.Demand, err error) error {
	if errors.Is(err, ingest.ErrKeyReused) {
		return apiError(apperr.IdempotencyKeyReused, "the idempotency key started another run")
	}
	s.logger.ErrorContext(ctx, "start run failed", slog.String("workflow_id", d.WorkflowID.String()), slog.Any("error", err))
	return apiError(apperr.EngineUnavailable, "run not started, retry later")
}
