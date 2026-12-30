package httpapi

import (
	"context"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

// ListServiceOptions implements GET /v1/services/{serviceId}/options.
func (s *Server) ListServiceOptions(ctx context.Context, request ListServiceOptionsRequestObject) (ListServiceOptionsResponseObject, error) {
	ctx, cancel := context.WithTimeout(ctx, s.connectorTimeout)
	defer cancel()
	ask := &connectorv1.ListOptionsRequest{ProviderId: request.ServiceId, Source: request.Params.Source}
	if parent := request.Params.Parent; parent != nil {
		ask.Parent = *parent
	}
	if search := request.Params.Q; search != nil {
		ask.Query = *search
	}
	if limit := request.Params.Limit; limit != nil {
		ask.Limit = int32(*limit) //nolint:gosec // G115: the contract bounds it to 100
	}
	if cursor := request.Params.Cursor; cursor != nil {
		ask.Cursor = *cursor
	}
	res, err := s.connector.ListOptions(ctx, ask)
	if err != nil {
		return nil, err
	}
	page := OptionPage{Items: make([]Option, 0, len(res.GetOptions())), NextCursor: optional(res.GetNextCursor())}
	for _, option := range res.GetOptions() {
		page.Items = append(page.Items, Option{Value: option.GetValue(), Label: option.GetLabel()})
	}
	id := requestid.FromContext(ctx)
	return ListServiceOptions200JSONResponse{Body: page, Headers: ListServiceOptions200ResponseHeaders{XRequestID: &id}}, nil
}
