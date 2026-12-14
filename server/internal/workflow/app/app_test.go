package app_test

import (
	"context"
	"testing"
	"time"
	"uuid"

	"google.golang.org/grpc"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
	"github.com/Chezrush/AREA/server/internal/workflow/app"
)

// cancellingStore saves, then cancels the request, as a client that hangs up.
type cancellingStore struct {
	app.Store
	cancel context.CancelFunc
}

func (s cancellingStore) SetEnabled(context.Context, uuid.UUID, uuid.UUID, bool, time.Time) (app.Workflow, error) {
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

func (vanishedKeyStore) Create(context.Context, app.Workflow, *app.Key) error { return app.ErrKeyUsed }

type acceptsAll struct{}

func (acceptsAll) Validate(context.Context, *workflowv1.Graph) ([]*workflowv1.Violation, error) {
	return nil, nil
}

func TestAKeyThatVanishesNeverGivesAnEmptyWorkflow(t *testing.T) {
	service := app.New(vanishedKeyStore{}, acceptsAll{}, &hooks{}, clock.System{}, time.Second)
	_, err := service.Create(context.Background(), uuid.NewV7(), "a", &workflowv1.Graph{}, "key")
	if got := apperr.From(err).Code; err == nil || got != apperr.IdempotencyInProgress {
		t.Errorf("error = %v", err)
	}
}

func TestASavedChangeIsSentEvenWhenTheCallerHasGone(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	engine := &hooks{err: context.Canceled}
	service := app.New(cancellingStore{cancel: cancel}, nil, engine, clock.System{}, time.Second)
	if _, err := service.SetEnabled(ctx, uuid.NewV7(), uuid.NewV7(), true); err != nil {
		t.Fatal(err)
	}
	if engine.err != nil {
		t.Errorf("the hook was sent with a dead context: %v", engine.err)
	}
}
