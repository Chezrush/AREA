package app_test

import (
	"context"
	"testing"
	"time"
	"uuid"

	"google.golang.org/grpc"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
	"github.com/Chezrush/AREA/server/internal/workflow/app"
)

// oneStore has one workflow, which uses the service demo.
type oneStore struct {
	app.Store
	id uuid.UUID
}

func (s oneStore) Overviews(context.Context, uuid.UUID, string) ([]app.Overview, error) {
	return []app.Overview{{ID: s.id, Matches: true, ProviderIDs: []string{"demo"}}}, nil
}

func (s oneStore) List(context.Context, uuid.UUID, []uuid.UUID) ([]app.Workflow, error) {
	return []app.Workflow{{ID: s.id, Graph: &workflowv1.Graph{Nodes: []*workflowv1.Node{{Id: "trigger", ProviderId: "demo"}}}}}, nil
}

// gate is engine and connector: each answers once open, or when its caller
// gives up.
type gate struct {
	engine
	engineAsked, connectorAsked chan struct{}
	engineOpen, connectorOpen   <-chan struct{}
}

func (g *gate) LatestRuns(ctx context.Context, _ *enginev1.LatestRunsRequest, _ ...grpc.CallOption) (*enginev1.LatestRunsResponse, error) {
	close(g.engineAsked)
	select {
	case <-g.engineOpen:
		return &enginev1.LatestRunsResponse{}, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (g *gate) CheckConnections(ctx context.Context, _ *connectorv1.CheckConnectionsRequest, _ ...grpc.CallOption) (*connectorv1.CheckConnectionsResponse, error) {
	close(g.connectorAsked)
	select {
	case <-g.connectorOpen:
		return &connectorv1.CheckConnectionsResponse{}, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func TestTheListWaitsForEngineAndConnectorTogetherAndNotForLong(t *testing.T) {
	open, never := make(chan struct{}), make(chan struct{})
	close(open)
	for name, tc := range map[string]struct {
		arrange  func(*gate)
		complete bool
	}{
		// Each one answers after the other was asked: one at a time, neither would.
		"each waits for the other": {func(g *gate) { g.engineOpen, g.connectorOpen = g.connectorAsked, g.engineAsked }, true},
		"engine hangs":             {func(g *gate) { g.engineOpen, g.connectorOpen = never, open }, false},
		"connector hangs":          {func(g *gate) { g.engineOpen, g.connectorOpen = open, never }, false},
	} {
		t.Run(name, func(t *testing.T) {
			g := &gate{engineAsked: make(chan struct{}), connectorAsked: make(chan struct{})}
			tc.arrange(g)
			service := app.New(oneStore{id: uuid.NewV7()}, nil, g, g, clock.System{}, app.Timeouts{Connector: time.Hour, Engine: time.Hour})
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			page, err := service.List(ctx, uuid.NewV7(), app.Filter{}, app.DefaultLimit, "")
			if err != nil || len(page.Items) != 1 {
				t.Fatalf("list = %+v, %v", page, err)
			}
			if ctx.Err() != nil {
				t.Error("the list waited as long as its caller")
			}
			attention := page.Items[0].Summary.GetAttention()
			if (attention == workflowv1.Attention_ATTENTION_NONE) != tc.complete || (page.Missing == nil) != tc.complete {
				t.Errorf("attention %v, missing %v", attention, page.Missing)
			}
		})
	}
}
