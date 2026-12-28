package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/grpc"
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

func someCatalogue(t *testing.T) *connectorv1.GetCatalogResponse {
	t.Helper()
	schema, err := structpb.NewStruct(map[string]any{"properties": map[string]any{
		"folder": map[string]any{"type": "string", "personal": true},
		"text":   map[string]any{"type": "string"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	return &connectorv1.GetCatalogResponse{Providers: []*connectorv1.Provider{{
		Id:        "demo",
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
		Actions:   map[string]portable.Component{"new_item": {"folder": {Personal: true}, "text": {}}},
		Reactions: map[string]portable.Component{"note": {}},
	}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("catalogue (-want +got):\n%s", diff)
	}
}

func TestConnectorUnreachable(t *testing.T) {
	_, err := services.New(fakeConnector{err: errors.New("down")}, time.Second).Catalogue(t.Context())
	if e, ok := errors.AsType[*apperr.Error](err); !ok || e.Code != apperr.ServerUnavailable {
		t.Errorf("error = %v, want server.unavailable", err)
	}
}
