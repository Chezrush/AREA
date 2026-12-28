// Package services reads from connector what the workflows need to know of the
// services: their components, their parameters and the accounts that a user connected.
package services

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/structpb"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/authtoken"
	"github.com/Chezrush/AREA/server/internal/workflow/app/portable"
)

// Connector is the part of the gRPC client of connector that this package calls.
type Connector interface {
	GetCatalog(ctx context.Context, in *connectorv1.GetCatalogRequest, opts ...grpc.CallOption) (*connectorv1.GetCatalogResponse, error)
	ListConnections(ctx context.Context, in *connectorv1.ListConnectionsRequest, opts ...grpc.CallOption) (*connectorv1.ListConnectionsResponse, error)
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
	_, catalogue, err := r.catalogue(ctx)
	return catalogue, err
}

// Known reads both at once: a request waits for connector one time only.
func (r *Reader) Known(ctx context.Context) (portable.Known, error) {
	var known portable.Known
	var catalogueErr, accountsErr error
	var reads sync.WaitGroup
	reads.Go(func() { known.Source, known.Catalogue, catalogueErr = r.catalogue(ctx) })
	reads.Go(func() { known.Accounts, accountsErr = r.accounts(ctx) })
	reads.Wait()
	if catalogueErr != nil {
		return portable.Known{}, catalogueErr
	}
	return known, accountsErr
}

func (r *Reader) catalogue(ctx context.Context) (*connectorv1.GetCatalogResponse, portable.Catalogue, error) {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()
	response, err := r.connector.GetCatalog(ctx, &connectorv1.GetCatalogRequest{})
	if err != nil {
		return nil, nil, apperr.Wrap(apperr.ServerUnavailable, err, "The service catalogue cannot be read.")
	}
	catalogue := portable.Catalogue{}
	for _, provider := range response.GetProviders() {
		service := portable.CatalogueService{
			NeedsAccount: provider.GetAuthType() != connectorv1.AuthType_AUTH_TYPE_NONE,
			Actions:      map[string]portable.Component{}, Reactions: map[string]portable.Component{},
		}
		for _, action := range provider.GetActions() {
			if service.Actions[action.GetId()], err = component(action.GetParamsSchema()); err != nil {
				return nil, nil, err
			}
		}
		for _, reaction := range provider.GetReactions() {
			if service.Reactions[reaction.GetId()], err = component(reaction.GetParamsSchema()); err != nil {
				return nil, nil, err
			}
		}
		catalogue[provider.GetId()] = service
	}
	return response, catalogue, nil
}

// maxAccounts is the largest page of connector. A user has one connection per
// service, so one page holds them all while the catalogue has fewer services.
const maxAccounts = 100

// accounts asks connector for the user of the call, with the token of that call.
func (r *Reader) accounts(ctx context.Context) (map[string]portable.Account, error) {
	ctx, cancel := context.WithTimeout(authtoken.Forward(ctx), r.timeout)
	defer cancel()
	response, err := r.connector.ListConnections(ctx, &connectorv1.ListConnectionsRequest{Limit: maxAccounts})
	if err != nil {
		return nil, apperr.Wrap(apperr.ServerUnavailable, err, "The connected services cannot be read.")
	}
	accounts := map[string]portable.Account{}
	for _, c := range response.GetConnections() {
		accounts[c.GetProviderId()] = portable.Account{
			Label: c.GetAccountLabel(), NeedsReauth: c.GetStatus() != connectorv1.ConnectionStatus_CONNECTION_STATUS_CONNECTED,
		}
	}
	return accounts, nil
}

// component reads the parameters of a params schema.
func component(schema *structpb.Struct) (portable.Component, error) {
	var declared struct {
		Required   []string `json:"required"`
		Properties map[string]struct {
			Label    portable.Text `json:"label"`
			Personal bool          `json:"personal"`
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
		params[name] = portable.Param{Personal: p.Personal, Required: slices.Contains(declared.Required, name), Label: p.Label}
	}
	return params, nil
}
