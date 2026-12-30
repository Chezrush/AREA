package services_test

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/workflow/app/portable"
	"github.com/Chezrush/AREA/server/internal/workflow/services"
)

type fakeConnector struct {
	catalogue *connectorv1.GetCatalogResponse
	err       error
}

func (f fakeConnector) GetCatalog(context.Context, *connectorv1.GetCatalogRequest, ...grpc.CallOption) (*connectorv1.GetCatalogResponse, error) {
	return f.catalogue, f.err
}

func (f fakeConnector) ListConnections(ctx context.Context, in *connectorv1.ListConnectionsRequest, _ ...grpc.CallOption) (*connectorv1.ListConnectionsResponse, error) {
	if sent, _ := metadata.FromOutgoingContext(ctx); in.GetLimit() != 100 || !slices.Equal(sent.Get("authorization"), []string{"Bearer token"}) {
		return nil, status.Error(codes.Unauthenticated, "the token of the user was not forwarded")
	}
	return &connectorv1.ListConnectionsResponse{Connections: []*connectorv1.Connection{
		{ProviderId: "demo", Status: connectorv1.ConnectionStatus_CONNECTION_STATUS_CONNECTED, AccountLabel: "ada"},
		{ProviderId: "other", Status: connectorv1.ConnectionStatus_CONNECTION_STATUS_NEEDS_REAUTH},
	}}, f.err
}

func someCatalogue(t *testing.T) *connectorv1.GetCatalogResponse {
	t.Helper()
	schema, err := structpb.NewStruct(map[string]any{"required": []any{"folder"}, "properties": map[string]any{
		"folder": map[string]any{"type": "string", "personal": true, "label": map[string]any{"en": "Folder", "fr": "Dossier"}},
		"text":   map[string]any{"type": "string"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	return &connectorv1.GetCatalogResponse{Providers: []*connectorv1.Provider{{
		Id:        "demo",
		AuthType:  connectorv1.AuthType_AUTH_TYPE_OAUTH2,
		Actions:   []*connectorv1.Action{{Id: "new_item", ParamsSchema: schema}},
		Reactions: []*connectorv1.Reaction{{Id: "note", ParamsSchema: &structpb.Struct{}}},
	}}}
}

func TestCatalogue(t *testing.T) {
	got, err := services.New(fakeConnector{catalogue: someCatalogue(t)}, time.Second).Catalogue(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	want := portable.Catalogue{"demo": {
		NeedsAccount: true,
		Actions:      map[string]portable.Component{"new_item": {"folder": {Personal: true, Required: true, Label: portable.Text{En: "Folder", Fr: "Dossier"}}, "text": {}}},
		Reactions:    map[string]portable.Component{"note": {}},
	}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("catalogue (-want +got):\n%s", diff)
	}
}

func TestKnownHoldsTheAccountsOfTheUserOfTheCall(t *testing.T) {
	served := metadata.NewIncomingContext(t.Context(), metadata.Pairs("authorization", "Bearer token"))
	source := someCatalogue(t)
	got, err := services.New(fakeConnector{catalogue: source}, time.Second).Known(served)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(map[string]portable.Account{"demo": {Label: "ada"}, "other": {NeedsReauth: true}}, got.Accounts); diff != "" {
		t.Errorf("accounts (-want +got):\n%s", diff)
	}
	if got.Source != source || !got.Catalogue["demo"].NeedsAccount {
		t.Errorf("catalogue = %v", got.Catalogue)
	}
}

// meeting answers a call once both have started.
type meeting struct {
	fakeConnector
	started *sync.WaitGroup
}

func (m meeting) wait(ctx context.Context) error {
	m.started.Done()
	both := make(chan struct{})
	go func() { m.started.Wait(); close(both) }()
	select {
	case <-both:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (m meeting) GetCatalog(ctx context.Context, _ *connectorv1.GetCatalogRequest, _ ...grpc.CallOption) (*connectorv1.GetCatalogResponse, error) {
	return m.catalogue, m.wait(ctx)
}

func (m meeting) ListConnections(ctx context.Context, _ *connectorv1.ListConnectionsRequest, _ ...grpc.CallOption) (*connectorv1.ListConnectionsResponse, error) {
	return &connectorv1.ListConnectionsResponse{}, m.wait(ctx)
}

// One after the other, a slow connector would take twice its deadline.
func TestKnownReadsBothAtTheSameTime(t *testing.T) {
	var started sync.WaitGroup
	started.Add(2)
	connector := meeting{fakeConnector{catalogue: someCatalogue(t)}, &started}
	if _, err := services.New(connector, 5*time.Second).Known(t.Context()); err != nil {
		t.Errorf("a call waited for the other to end: %v", err)
	}
}

func TestConnectorUnreachable(t *testing.T) {
	served := metadata.NewIncomingContext(t.Context(), metadata.Pairs("authorization", "Bearer token"))
	reader := services.New(fakeConnector{err: errors.New("down")}, time.Second)
	_, catalogue := reader.Catalogue(served)
	_, known := reader.Known(served)
	// The catalogue answers here, the accounts do not: the token is missing.
	_, accounts := services.New(fakeConnector{catalogue: someCatalogue(t)}, time.Second).Known(t.Context())
	for _, err := range []error{catalogue, known, accounts} {
		if e, ok := errors.AsType[*apperr.Error](err); !ok || e.Code != apperr.ServerUnavailable {
			t.Errorf("error = %v, want server.unavailable", err)
		}
	}
}
