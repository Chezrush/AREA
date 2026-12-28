// Package services reads from connector what the workflows need to know of the
// services: their components and parameters.
package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/structpb"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/workflow/app/portable"
)

// Connector is the part of the gRPC client of connector that this package calls.
type Connector interface {
	GetCatalog(ctx context.Context, in *connectorv1.GetCatalogRequest, opts ...grpc.CallOption) (*connectorv1.GetCatalogResponse, error)
}

// Reader implements portable.Services.
type Reader struct {
	connector Connector
	timeout   time.Duration
}

var _ portable.Services = (*Reader)(nil)

// New returns a reader whose calls wait at most timeout.
func New(connector Connector, timeout time.Duration) *Reader {
	return &Reader{connector: connector, timeout: timeout}
}

// Catalogue returns every service with its components.
func (r *Reader) Catalogue(ctx context.Context) (portable.Catalogue, error) {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()
	response, err := r.connector.GetCatalog(ctx, &connectorv1.GetCatalogRequest{})
	if err != nil {
		return nil, apperr.Wrap(apperr.ServerUnavailable, err, "The service catalogue cannot be read.")
	}
	catalogue := portable.Catalogue{}
	for _, provider := range response.GetProviders() {
		service := portable.CatalogueService{
			Actions: map[string]portable.Component{}, Reactions: map[string]portable.Component{},
		}
		for _, action := range provider.GetActions() {
			if service.Actions[action.GetId()], err = component(action.GetParamsSchema()); err != nil {
				return nil, err
			}
		}
		for _, reaction := range provider.GetReactions() {
			if service.Reactions[reaction.GetId()], err = component(reaction.GetParamsSchema()); err != nil {
				return nil, err
			}
		}
		catalogue[provider.GetId()] = service
	}
	return catalogue, nil
}

// component reads the parameters of a params schema.
func component(schema *structpb.Struct) (portable.Component, error) {
	var declared struct {
		Properties map[string]struct {
			Personal bool `json:"personal"`
		} `json:"properties"`
	}
	encoded, err := schema.MarshalJSON()
	if err == nil {
		err = json.Unmarshal(encoded, &declared)
	}
	if err != nil {
		return nil, fmt.Errorf("read a params schema of the catalogue: %w", err)
	}
	params := portable.Component{}
	for name, p := range declared.Properties {
		params[name] = portable.Param{Personal: p.Personal}
	}
	return params, nil
}
