package grpcapi_test

import (
	"context"
	"errors"
	"log/slog"
	"slices"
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
	// provider is the filter of the last list, and id the last connection asked.
	provider, id string
	// back is where the last authorization returns, and answered what the
	// provider sent.
	back     app.Return
	answered []string
	err      error
}

func (f *fakeConnections) Get(_ context.Context, userID uuid.UUID, id string) (app.Connection, error) {
	f.user, f.id = userID, id
	return app.Connection{
		ID: uuid.NewV7(), ProviderID: "github", Status: app.StatusNeedsReauth, StatusReason: app.ReasonExpired,
		StatusChangedAt: time.Unix(5, 0), Scopes: []string{"read", "forgotten"},
	}, f.err
}

func (f *fakeConnections) Disconnect(_ context.Context, userID uuid.UUID, id string) error {
	f.user, f.id = userID, id
	return f.err
}

func (f *fakeConnections) List(_ context.Context, userID uuid.UUID, providerID string, _ int, _ string) ([]app.Connection, string, error) {
	f.user, f.provider = userID, providerID
	return []app.Connection{
		{ID: uuid.NewV7(), ProviderID: "github", Status: app.StatusConnected, AccountLabel: "octocat", CreatedAt: time.Unix(0, 0)},
		{ID: uuid.NewV7(), ProviderID: "discord", Status: app.StatusNeedsReauth, StatusReason: app.ReasonRevoked},
	}, "next", f.err
}

func (f *fakeConnections) Check(_ context.Context, userID uuid.UUID, _ []string) ([]app.Status, error) {
	f.user = userID
	return []app.Status{app.StatusConnected, app.StatusNeedsReauth, app.StatusMissing}, f.err
}

func (f *fakeConnections) ReturnToApp(_ context.Context, state, code, providerError string) (string, error) {
	f.answered = []string{state, code, providerError}
	return "area://services?ticket=t", f.err
}

func (f *fakeConnections) Finish(_ context.Context, userID uuid.UUID, ticket string) (string, error) {
	f.user, f.id = userID, ticket
	return "github", f.err
}

func (f *fakeConnections) Start(_ context.Context, userID uuid.UUID, providerID string, back app.Return) (string, error) {
	f.user, f.back = userID, back
	return "https://provider.example/" + providerID, f.err
}

func (f *fakeConnections) Complete(_ context.Context, userID uuid.UUID, _, _, _ string) (string, error) {
	f.user = userID
	return "github", f.err
}

func server(connections *fakeConnections) *grpcapi.Server {
	return grpcapi.New(&connectorv1.GetCatalogResponse{Providers: []*connectorv1.Provider{
		{Id: "other", Permissions: []*connectorv1.Permission{{Scope: "read"}}},
		{Id: "github", Permissions: []*connectorv1.Permission{
			{Scope: "read", Description: &connectorv1.LocalizedText{En: "Read", Fr: "Lire"}}, {Scope: "write"},
		}},
	}}, connections, nil, slog.New(slog.DiscardHandler))
}

func TestTheUserIsTheOneOfTheToken(t *testing.T) {
	connections := &fakeConnections{}
	userID := uuid.NewV7()
	ctx := authtoken.WithUser(context.Background(), userID.String())

	list, err := server(connections).ListConnections(ctx, &connectorv1.ListConnectionsRequest{ProviderId: "github"})
	if err != nil || connections.user != userID || connections.provider != "github" || list.GetNextCursor() != "next" || len(list.GetConnections()) != 2 {
		t.Fatalf("ListConnections() = %v, %v for %v", list, err, connections.user)
	}
	first, second := list.GetConnections()[0], list.GetConnections()[1]
	if first.GetStatus() != connectorv1.ConnectionStatus_CONNECTION_STATUS_CONNECTED || first.GetAccountLabel() != "octocat" ||
		first.GetStatusReason() != 0 || second.GetStatus() != connectorv1.ConnectionStatus_CONNECTION_STATUS_NEEDS_REAUTH ||
		second.GetStatusReason() != connectorv1.ConnectionStatusReason_CONNECTION_STATUS_REASON_REVOKED {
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

// What the user allowed is told in the words of the catalogue.
func TestGetConnection(t *testing.T) {
	connections := &fakeConnections{}
	userID := uuid.NewV7()
	res, err := server(connections).GetConnection(authtoken.WithUser(context.Background(), userID.String()), &connectorv1.GetConnectionRequest{ConnectionId: "asked"})
	if err != nil || connections.user != userID || connections.id != "asked" {
		t.Fatalf("GetConnection() = %v, %v for %v", res, err, connections)
	}
	c := res.GetConnection()
	if c.GetStatusReason() != connectorv1.ConnectionStatusReason_CONNECTION_STATUS_REASON_EXPIRED || c.GetStatusChangedAt().GetSeconds() != 5 {
		t.Errorf("status: %v", c)
	}
	if granted := c.GetPermissions(); len(granted) != 1 || granted[0].GetScope() != "read" || granted[0].GetDescription().GetFr() != "Lire" {
		t.Errorf("permissions: %v", granted)
	}
}

func TestDeleteConnection(t *testing.T) {
	connections := &fakeConnections{}
	userID := uuid.NewV7()
	ctx := authtoken.WithUser(context.Background(), userID.String())
	if _, err := server(connections).DeleteConnection(ctx, &connectorv1.DeleteConnectionRequest{ConnectionId: "asked"}); err != nil || connections.user != userID || connections.id != "asked" {
		t.Errorf("DeleteConnection() = %v for %v", err, connections)
	}
	connections.err = apperr.New(apperr.ConnectionNotFound, "No such connection.")
	if _, err := server(connections).DeleteConnection(ctx, &connectorv1.DeleteConnectionRequest{}); status.Code(err) != codes.NotFound {
		t.Errorf("unknown connection: %v", err)
	}
}

func TestAFlowOfTheApp(t *testing.T) {
	connections := &fakeConnections{}
	userID := uuid.NewV7()
	ctx := authtoken.WithUser(context.Background(), userID.String())
	for request, want := range map[*connectorv1.StartConnectionRequest]app.Return{
		{ProviderId: "github"}: {},
		{ProviderId: "github", Client: connectorv1.ClientKind_CLIENT_KIND_WEB, ReturnTo: "area://a"}:    {URL: "area://a"},
		{ProviderId: "github", Client: connectorv1.ClientKind_CLIENT_KIND_MOBILE, ReturnTo: "area://a"}: {ToApp: true, URL: "area://a"},
	} {
		if _, err := server(connections).StartConnection(ctx, request); err != nil || connections.back != want {
			t.Errorf("StartConnection(%v): %+v, %v", request, connections.back, err)
		}
	}

	// The browser of the app has no session.
	link, err := server(connections).ReturnToApp(context.Background(), &connectorv1.ReturnToAppRequest{State: "s", Code: "c", Error: "e"})
	if err != nil || link.GetAppUrl() != "area://services?ticket=t" || !slices.Equal(connections.answered, []string{"s", "c", "e"}) {
		t.Errorf("ReturnToApp() = %v, %v for %q", link, err, connections.answered)
	}
	done, err := server(connections).FinishConnection(ctx, &connectorv1.FinishConnectionRequest{Ticket: "t"})
	if err != nil || done.GetProviderId() != "github" || connections.user != userID || connections.id != "t" {
		t.Errorf("FinishConnection() = %v, %v for %+v", done, err, connections)
	}
	if _, err := server(connections).FinishConnection(context.Background(), &connectorv1.FinishConnectionRequest{Ticket: "t"}); status.Code(err) != codes.Unauthenticated {
		t.Errorf("without a session: %v", err)
	}
}

func TestACallWithoutAUserIsRefused(t *testing.T) {
	connections := &fakeConnections{}
	for _, ctx := range []context.Context{context.Background(), authtoken.WithUser(context.Background(), "not-an-id")} {
		_, err := server(connections).ListConnections(ctx, &connectorv1.ListConnectionsRequest{})
		if status.Code(err) != codes.Unauthenticated {
			t.Errorf("ListConnections() = %v", err)
		}
		_, err = server(connections).GetConnection(ctx, &connectorv1.GetConnectionRequest{})
		if status.Code(err) != codes.Unauthenticated {
			t.Errorf("GetConnection() = %v", err)
		}
		_, err = server(connections).DeleteConnection(ctx, &connectorv1.DeleteConnectionRequest{})
		if status.Code(err) != codes.Unauthenticated {
			t.Errorf("DeleteConnection() = %v", err)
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
