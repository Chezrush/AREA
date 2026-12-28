package grpcapi

import (
	"context"
	"uuid"

	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	"github.com/Chezrush/AREA/server/internal/connector/app"
	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// Runner is the use cases of the actions and reactions served here.
type Runner interface {
	Poll(ctx context.Context, trigger app.Component, cursor []byte) (app.Batch, error)
	Execute(ctx context.Context, reaction app.Component, idempotencyKey string) (*structpb.Struct, error)
	Options(ctx context.Context, ask app.OptionQuery) ([]catalog.Option, string, error)
}

// Poll implements ConnectorService. The user is named by the calling service
// (see the contract).
func (s *Server) Poll(ctx context.Context, req *connectorv1.PollRequest) (*connectorv1.PollResponse, error) {
	trigger, err := component(req.GetUserId(), req.GetConnectionId(), req.GetProviderId(), req.GetTriggerId(), req.GetParams())
	if err != nil {
		return nil, s.apiError(ctx, "poll", err)
	}
	batch, err := s.runner.Poll(ctx, trigger, req.GetCursor())
	if err != nil {
		return nil, s.apiError(ctx, "poll", err)
	}
	response := &connectorv1.PollResponse{NextCursor: batch.Cursor, HasMore: batch.HasMore}
	for _, e := range batch.Events {
		response.Events = append(response.Events, &connectorv1.Event{
			ExternalId: e.ExternalID,
			OccurredAt: timestamppb.New(e.OccurredAt),
			Outputs:    e.Outputs,
		})
	}
	return response, nil
}

// Execute implements ConnectorService. The user is named by the calling service
// (see the contract).
func (s *Server) Execute(ctx context.Context, req *connectorv1.ExecuteRequest) (*connectorv1.ExecuteResponse, error) {
	reaction, err := component(req.GetUserId(), req.GetConnectionId(), req.GetProviderId(), req.GetReactionId(), req.GetParams())
	if err != nil {
		return nil, s.apiError(ctx, "execute", err)
	}
	outputs, err := s.runner.Execute(ctx, reaction, req.GetIdempotencyKey())
	if err != nil {
		return nil, s.apiError(ctx, "execute", err)
	}
	return &connectorv1.ExecuteResponse{Outputs: outputs}, nil
}

func component(userID, connectionID, providerID, id string, params *structpb.Struct) (app.Component, error) {
	user, err := uuid.Parse(userID)
	if err != nil {
		return app.Component{}, apperr.New(apperr.RequestInvalid, "The user id is unreadable.")
	}
	return app.Component{
		UserID:       user,
		ConnectionID: connectionID,
		ProviderID:   providerID,
		ID:           id,
		Params:       params.AsMap(),
	}, nil
}
