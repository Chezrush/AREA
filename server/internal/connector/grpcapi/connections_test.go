package grpcapi_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"
	"uuid"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	"github.com/Chezrush/AREA/server/internal/connector/app"
	"github.com/Chezrush/AREA/server/internal/connector/grpcapi"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/authtoken"
)

type fakeConnections struct {
	user uuid.UUID
	err  error
}

func (f *fakeConnections) List(_ context.Context, userID uuid.UUID, _ int, _ string) ([]app.Connection, string, error) {
	f.user = userID
	return []app.Connection{
		{ID: uuid.NewV7(), ProviderID: "github", Status: app.StatusConnected, AccountLabel: "octocat", CreatedAt: time.Unix(0, 0)},
		{ID: uuid.NewV7(), ProviderID: "discord", Status: app.StatusNeedsReauth},
	}, "next", f.err
}

func (f *fakeConnections) Start(_ context.Context, userID uuid.UUID, providerID string) (string, error) {
	f.user = userID
	return "https://provider.example/" + providerID, f.err
}

func (f *fakeConnections) Complete(_ context.Context, userID uuid.UUID, _, _, _ string) (string, error) {
	f.user = userID
	return "github", f.err
}

func server(connections *fakeConnections) *grpcapi.Server {
	return grpcapi.New(&connectorv1.GetCatalogResponse{}, connections, nil, slog.New(slog.DiscardHandler))
}

func TestTheUserIsTheOneOfTheToken(t *testing.T) {
	connections := &fakeConnections{}
	userID := uuid.NewV7()
	ctx := authtoken.WithUser(context.Background(), userID.String())

	list, err := server(connections).ListConnections(ctx, &connectorv1.ListConnectionsRequest{})
	if err != nil || connections.user != userID || list.GetNextCursor() != "next" || len(list.GetConnections()) != 2 {
		t.Fatalf("ListConnections() = %v, %v for %v", list, err, connections.user)
	}
	first, second := list.GetConnections()[0], list.GetConnections()[1]
	if first.GetStatus() != connectorv1.ConnectionStatus_CONNECTION_STATUS_CONNECTED || first.GetAccountLabel() != "octocat" ||
		second.GetStatus() != connectorv1.ConnectionStatus_CONNECTION_STATUS_NEEDS_REAUTH {
		t.Errorf("connections: %v", list.GetConnections())
	}
	started, err := server(connections).StartConnection(ctx, &connectorv1.StartConnectionRequest{ProviderId: "github"})
	if err != nil || started.GetAuthorizationUrl() != "https://provider.example/github" {
		t.Errorf("StartConnection() = %v, %v", started, err)
	}
	done, err := server(connections).CompleteConnection(ctx, &connectorv1.CompleteConnectionRequest{State: "s", Code: "c"})
	if err != nil || done.GetProviderId() != "github" {
		t.Errorf("CompleteConnection() = %v, %v", done, err)
	}
}

func TestACallWithoutAUserIsRefused(t *testing.T) {
	connections := &fakeConnections{}
	for _, ctx := range []context.Context{context.Background(), authtoken.WithUser(context.Background(), "not-an-id")} {
		_, err := server(connections).ListConnections(ctx, &connectorv1.ListConnectionsRequest{})
		if status.Code(err) != codes.Unauthenticated {
			t.Errorf("ListConnections() = %v", err)
		}
		_, err = server(connections).CompleteConnection(ctx, &connectorv1.CompleteConnectionRequest{})
		if status.Code(err) != codes.Unauthenticated {
			t.Errorf("CompleteConnection() = %v", err)
		}
	}
	if connections.user != (uuid.UUID{}) {
		t.Error("a use case ran without a user")
	}
}

func TestErrorsKeepTheirCode(t *testing.T) {
	ctx := authtoken.WithUser(context.Background(), uuid.NewV7().String())
	for name, test := range map[string]struct {
		err  error
		want codes.Code
		code apperr.Code
	}{
		"domain":     {apperr.New(apperr.ConnectionInvalidState, ""), codes.InvalidArgument, apperr.ConnectionInvalidState},
		"unexpected": {errors.New("secret detail"), codes.Internal, apperr.ServerInternal},
	} {
		_, err := server(&fakeConnections{err: test.err}).StartConnection(ctx, &connectorv1.StartConnectionRequest{})
		if status.Code(err) != test.want || apperr.From(err).Code != test.code {
			t.Errorf("%s: %v", name, err)
		}
	}
}
