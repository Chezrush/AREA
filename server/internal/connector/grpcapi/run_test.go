package grpcapi_test

import (
	"context"
	"log/slog"
	"testing"
	"time"
	"uuid"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	"github.com/Chezrush/AREA/server/internal/connector/app"
	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/connector/grpcapi"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

type fakeRunner struct {
	component   app.Component
	cursor, key string
	err         error
}

func (f *fakeRunner) Poll(_ context.Context, trigger app.Component, cursor []byte) (app.Batch, error) {
	f.component, f.cursor = trigger, string(cursor)
	outputs, _ := structpb.NewStruct(map[string]any{"title": "a"})
	return app.Batch{
		Events: []app.Event{{ExternalID: "1", OccurredAt: time.Unix(5, 0), Outputs: outputs}},
		Cursor: []byte("next"), HasMore: true,
	}, f.err
}

func (f *fakeRunner) Execute(_ context.Context, reaction app.Component, key string) (*structpb.Struct, error) {
	f.component, f.key = reaction, key
	outputs, _ := structpb.NewStruct(map[string]any{"id": "m1"})
	return outputs, f.err
}

func runServer(runner *fakeRunner) *grpcapi.Server {
	return grpcapi.New(&connectorv1.GetCatalogResponse{}, &fakeConnections{}, runner, slog.New(slog.DiscardHandler))
}

func TestPollAndExecuteTravelBothWays(t *testing.T) {
	runner := &fakeRunner{}
	user := uuid.NewV7()
	params, _ := structpb.NewStruct(map[string]any{"list": "inbox"})

	polled, err := runServer(runner).Poll(context.Background(), &connectorv1.PollRequest{
		UserId: user.String(), ConnectionId: "c", ProviderId: "p", TriggerId: "t", Params: params, Cursor: []byte("from"),
	})
	if err != nil {
		t.Fatalf("Poll(): %v", err)
	}
	got := runner.component
	if got.UserID != user || got.ConnectionID != "c" || got.ProviderID != "p" || got.ID != "t" || got.Params["list"] != "inbox" || runner.cursor != "from" {
		t.Errorf("component: %+v from %q", got, runner.cursor)
	}
	event := polled.GetEvents()[0]
	if string(polled.GetNextCursor()) != "next" || !polled.GetHasMore() || event.GetExternalId() != "1" ||
		event.GetOccurredAt().GetSeconds() != 5 || event.GetOutputs().AsMap()["title"] != "a" {
		t.Errorf("response: %v", polled)
	}

	executed, err := runServer(runner).Execute(context.Background(), &connectorv1.ExecuteRequest{
		UserId: user.String(), ProviderId: "p", ReactionId: "r", IdempotencyKey: "run:node",
	})
	if err != nil || executed.GetOutputs().AsMap()["id"] != "m1" || runner.key != "run:node" || runner.component.ID != "r" {
		t.Errorf("Execute() = %v, %v for %+v", executed, err, runner.component)
	}
}

func TestAnUnreadableUserIsRefused(t *testing.T) {
	runner := &fakeRunner{}
	_, err := runServer(runner).Poll(context.Background(), &connectorv1.PollRequest{UserId: "x"})
	if status.Code(err) != codes.InvalidArgument || apperr.From(err).Code != apperr.RequestInvalid {
		t.Errorf("Poll() = %v", err)
	}
	_, err = runServer(runner).Execute(context.Background(), &connectorv1.ExecuteRequest{})
	if status.Code(err) != codes.InvalidArgument || runner.component.ProviderID != "" || runner.key != "" {
		t.Errorf("Execute() = %v", err)
	}
}

func TestARateLimitSaysHowLongToWait(t *testing.T) {
	for name, test := range map[string]struct {
		err   error
		code  codes.Code
		delay time.Duration
	}{
		"with a delay": {apperr.Wrap(apperr.ProviderRateLimited, catalog.RateLimitedError{RetryAfter: time.Minute}, "wait"), codes.ResourceExhausted, time.Minute},
		"without":      {apperr.New(apperr.ProviderRateLimited, "wait"), codes.ResourceExhausted, 0},
		"in progress":  {apperr.New(apperr.IdempotencyInProgress, "running"), codes.Aborted, -1},
	} {
		_, err := runServer(&fakeRunner{err: test.err}).Execute(context.Background(), &connectorv1.ExecuteRequest{UserId: uuid.NewV7().String()})
		if status.Code(err) != test.code {
			t.Errorf("%s: %v", name, err)
		}
		delay := time.Duration(-1)
		var domain string
		for _, detail := range status.Convert(err).Details() {
			switch d := detail.(type) {
			case *errdetails.RetryInfo:
				delay = d.GetRetryDelay().AsDuration()
			case *errdetails.ErrorInfo:
				domain = d.GetDomain()
			}
		}
		if delay != test.delay || domain != "area.connector" {
			t.Errorf("%s: delay %v, domain %q", name, delay, domain)
		}
	}
}
