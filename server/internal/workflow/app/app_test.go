package app_test

import (
	"context"
	"strings"
	"testing"
	"time"
	"uuid"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/structpb"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
	"github.com/Chezrush/AREA/server/internal/workflow/app"
)

var timeouts = app.Timeouts{Connector: time.Second, Engine: time.Second}

// cancellingStore saves, then cancels the request, as a client that hangs up.
type cancellingStore struct {
	app.Store
	cancel context.CancelFunc
}

func (s cancellingStore) Get(context.Context, uuid.UUID, uuid.UUID) (app.Workflow, error) {
	return app.Workflow{}, nil
}

func (s cancellingStore) Patch(context.Context, uuid.UUID, uuid.UUID, *int64, app.Change, time.Time) (app.Workflow, error) {
	s.cancel()
	return app.Workflow{Revision: 2}, nil
}

type engine struct{ err error }

func (e *engine) SetHook(ctx context.Context, _ *enginev1.SetHookRequest, _ ...grpc.CallOption) (*enginev1.SetHookResponse, error) {
	e.err = ctx.Err()
	return &enginev1.SetHookResponse{}, nil
}

func (*engine) LatestRuns(context.Context, *enginev1.LatestRunsRequest, ...grpc.CallOption) (*enginev1.LatestRunsResponse, error) {
	return &enginev1.LatestRunsResponse{}, nil
}

// vanishedKeyStore says that a key is used, then does not find it.
type vanishedKeyStore struct{ app.Store }

func (vanishedKeyStore) Creation(context.Context, uuid.UUID, string) (app.Creation, error) {
	return app.Creation{}, app.ErrNotFound
}

func (vanishedKeyStore) Create(context.Context, app.Workflow, *app.Key, int) error {
	return app.ErrKeyUsed
}

type acceptsAll struct{}

func (acceptsAll) Validate(context.Context, *workflowv1.Graph) ([]*workflowv1.Violation, error) {
	return nil, nil
}

func (acceptsAll) TriggerValues(context.Context, *workflowv1.Graph, *structpb.Struct) ([]apperr.Field, error) {
	return nil, nil
}

func TestAKeyThatVanishesNeverGivesAnEmptyWorkflow(t *testing.T) {
	service := app.New(vanishedKeyStore{}, acceptsAll{}, &engine{}, nil, clock.System{}, timeouts)
	_, err := service.Create(context.Background(), uuid.NewV7(), app.Draft{Name: "a", Graph: &workflowv1.Graph{}}, "key")
	if got := apperr.From(err).Code; err == nil || got != apperr.IdempotencyInProgress {
		t.Errorf("error = %v", err)
	}
}

func TestASavedChangeIsSentEvenWhenTheCallerHasGone(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	watcher := &engine{err: context.Canceled}
	service := app.New(cancellingStore{cancel: cancel}, nil, watcher, nil, clock.System{}, timeouts)
	if _, err := service.SetEnabled(ctx, uuid.NewV7(), uuid.NewV7(), true); err != nil {
		t.Fatal(err)
	}
	if watcher.err != nil {
		t.Errorf("the hook was sent with a dead context: %v", watcher.err)
	}
}

// changingStore holds a paused workflow that another change always overtakes.
type changingStore struct {
	app.Store
	saves int
}

func (*changingStore) Get(_ context.Context, userID, id uuid.UUID) (app.Workflow, error) {
	return app.Workflow{ID: id, UserID: userID, Graph: &workflowv1.Graph{Nodes: []*workflowv1.Node{{Id: "trigger", ProviderId: "demo"}}}}, nil
}

func (s *changingStore) Patch(context.Context, uuid.UUID, uuid.UUID, *int64, app.Change, time.Time) (app.Workflow, error) {
	s.saves++
	return app.Workflow{}, app.ErrNotFound
}

func TestASaveThatIsAlwaysOvertakenEnds(t *testing.T) {
	store := &changingStore{}
	service := app.New(store, nil, &engine{}, &accounts{}, clock.System{}, timeouts)
	_, err := service.SetEnabled(context.Background(), uuid.NewV7(), uuid.NewV7(), true)
	if got := apperr.From(err).Code; err == nil || got != apperr.ServerUnavailable || store.saves != 10 {
		t.Errorf("error = %v after %d saves", err, store.saves)
	}
}

// accounts has every service connected and records the time left to each call.
type accounts struct{ left []time.Duration }

func (a *accounts) CheckConnections(ctx context.Context, _ *connectorv1.CheckConnectionsRequest, _ ...grpc.CallOption) (*connectorv1.CheckConnectionsResponse, error) {
	deadline, _ := ctx.Deadline()
	a.left = append(a.left, time.Until(deadline))
	return &connectorv1.CheckConnectionsResponse{}, nil
}

// What an answer can do without must not wait for a connector that hangs; the
// check that decides of a save has the configured time.
func TestBlockersWaitLessThanTheCheck(t *testing.T) {
	connector := &accounts{}
	service := app.New(&changingStore{}, nil, &engine{}, connector, clock.System{}, app.Timeouts{Connector: time.Hour, Engine: time.Hour})
	w, err := service.Get(context.Background(), uuid.NewV7(), uuid.NewV7())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.Blockers(context.Background(), w); err != nil {
		t.Fatal(err)
	}
	if _, err := service.SetEnabled(context.Background(), w.UserID, w.ID, true); err == nil {
		t.Fatal("the store accepted the change")
	}
	if len(connector.left) < 2 || connector.left[0] > time.Second || connector.left[1] < time.Minute {
		t.Errorf("time left to each call: %v", connector.left)
	}
}

// largeStore has 100 workflows with large graphs, and counts those it gave.
type largeStore struct {
	app.Store
	given int
}

func (*largeStore) Overviews(context.Context, uuid.UUID, string) ([]app.Overview, error) {
	list := make([]app.Overview, app.MaxLimit)
	for i := range list {
		list[i].ID, list[i].Matches = uuid.NewV7(), true
	}
	return list, nil
}

func (s *largeStore) List(_ context.Context, _ uuid.UUID, ids []uuid.UUID) ([]app.Workflow, error) {
	s.given += len(ids)
	list := make([]app.Workflow, len(ids))
	for i, id := range ids {
		list[i] = app.Workflow{ID: id, Graph: &workflowv1.Graph{Nodes: []*workflowv1.Node{{Id: strings.Repeat("x", 250<<10)}}}}
	}
	return list, nil
}

func TestListReadsLittleMoreThanOnePage(t *testing.T) {
	store := &largeStore{}
	service := app.New(store, nil, &engine{}, nil, clock.System{}, timeouts)
	page, err := service.List(context.Background(), uuid.NewV7(), app.Filter{}, app.MaxLimit, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 12 || page.Next == "" || store.given != 25 {
		t.Errorf("%d workflows, cursor %q, %d read; want 12, a cursor and 25", len(page.Items), page.Next, store.given)
	}
}
