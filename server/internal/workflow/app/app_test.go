package app_test

import (
	"context"
	"strings"
	"testing"
	"time"
	"uuid"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/structpb"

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

func (s cancellingStore) Patch(context.Context, uuid.UUID, uuid.UUID, app.Change, time.Time) (app.Workflow, error) {
	s.cancel()
	return app.Workflow{Revision: 2}, nil
}

type hooks struct{ err error }

func (h *hooks) SetHook(ctx context.Context, _ *enginev1.SetHookRequest, _ ...grpc.CallOption) (*enginev1.SetHookResponse, error) {
	h.err = ctx.Err()
	return &enginev1.SetHookResponse{}, nil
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
	service := app.New(vanishedKeyStore{}, acceptsAll{}, &hooks{}, nil, clock.System{}, timeouts)
	_, err := service.Create(context.Background(), uuid.NewV7(), app.Draft{Name: "a", Graph: &workflowv1.Graph{}}, "key")
	if got := apperr.From(err).Code; err == nil || got != apperr.IdempotencyInProgress {
		t.Errorf("error = %v", err)
	}
}

func TestASavedChangeIsSentEvenWhenTheCallerHasGone(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	engine := &hooks{err: context.Canceled}
	service := app.New(cancellingStore{cancel: cancel}, nil, engine, nil, clock.System{}, timeouts)
	if _, err := service.SetEnabled(ctx, uuid.NewV7(), uuid.NewV7(), true); err != nil {
		t.Fatal(err)
	}
	if engine.err != nil {
		t.Errorf("the hook was sent with a dead context: %v", engine.err)
	}
}

// endlessStore always has more large workflows, and counts those it gave.
type endlessStore struct {
	app.Store
	given int
}

func (s *endlessStore) List(_ context.Context, _ uuid.UUID, _ *app.Cursor, limit int) ([]app.Workflow, error) {
	s.given += limit
	list := make([]app.Workflow, limit)
	for i := range list {
		list[i] = app.Workflow{ID: uuid.NewV7(), Graph: &workflowv1.Graph{Nodes: []*workflowv1.Node{{Id: strings.Repeat("x", 250<<10)}}}}
	}
	return list, nil
}

func TestListReadsLittleMoreThanOnePage(t *testing.T) {
	store := &endlessStore{}
	service := app.New(store, nil, nil, nil, clock.System{}, timeouts)
	page, next, err := service.List(context.Background(), uuid.NewV7(), app.MaxLimit, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(page) != 12 || next == "" || store.given != 25 {
		t.Errorf("%d workflows, cursor %q, %d read; want 12, a cursor and 25", len(page), next, store.given)
	}
}
