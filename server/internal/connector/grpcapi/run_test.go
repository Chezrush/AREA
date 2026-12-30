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
	"github.com/Chezrush/AREA/server/internal/platform/authtoken"
)

type fakeRunner struct {
	component   app.Component
	cursor, key string
	query       app.OptionQuery
	err         error
}

func (f *fakeRunner) Options(_ context.Context, ask app.OptionQuery) ([]catalog.Option, string, error) {
	f.query = ask
	return []catalog.Option{{Value: "octo/repo", Label: "repo"}}, "next", f.err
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

func TestListOptions(t *testing.T) {
	runner := &fakeRunner{}
	user := uuid.NewV7()
	ask := &connectorv1.ListOptionsRequest{ProviderId: "p", Source: "p.items", Parent: "a", Query: "q", Limit: 5, Cursor: "c"}
	res, err := runServer(runner).ListOptions(authtoken.WithUser(context.Background(), user.String()), ask)
	if err != nil || res.GetNextCursor() != "next" || len(res.GetOptions()) != 1 ||
		res.GetOptions()[0].GetValue() != "octo/repo" || res.GetOptions()[0].GetLabel() != "repo" {
		t.Fatalf("ListOptions() = %v, %v", res, err)
	}
	want := app.OptionQuery{UserID: user, ProviderID: "p", Source: "p.items", Parent: "a", Search: "q", Limit: 5, Cursor: "c"}
	if runner.query != want {
		t.Errorf("asked %+v", runner.query)
	}

	// The user is the one of the token, and nobody else.
	runner.query = app.OptionQuery{}
	_, err = runServer(runner).ListOptions(context.Background(), ask)
	if status.Code(err) != codes.Unauthenticated || runner.query != (app.OptionQuery{}) {
		t.Errorf("without user: %v, asked %+v", err, runner.query)
	}

	runner.err = apperr.Wrap(apperr.ProviderRateLimited, catalog.RateLimitedError{RetryAfter: 7 * time.Second}, "wait")
	_, err = runServer(runner).ListOptions(authtoken.WithUser(context.Background(), user.String()), ask)
	if e := apperr.From(err); e.Code != apperr.ProviderRateLimited || e.RetryAfter != 7*time.Second {
		t.Errorf("rate limit: %+v", e)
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
