package grpcapi_test

import (
	"context"
	"errors"
	"testing"
	"uuid"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/testing/protocmp"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
)

func TestCheckConnectionsAnswersInOrder(t *testing.T) {
	connections, userID := &fakeConnections{}, uuid.NewV7()
	// No token: the caller names the user.
	got, err := server(connections).CheckConnections(context.Background(), &connectorv1.CheckConnectionsRequest{
		UserId: userID.String(), ProviderIds: []string{"github", "discord", "spotify"},
	})
	if err != nil || connections.user != userID {
		t.Fatalf("CheckConnections() = %v for %v", err, connections.user)
	}
	want := &connectorv1.CheckConnectionsResponse{Checks: []*connectorv1.ConnectionCheck{
		{ProviderId: "github", Status: connectorv1.CheckStatus_CHECK_STATUS_CONNECTED},
		{ProviderId: "discord", Status: connectorv1.CheckStatus_CHECK_STATUS_NEEDS_REAUTH},
		{ProviderId: "spotify", Status: connectorv1.CheckStatus_CHECK_STATUS_MISSING},
	}}
	if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
		t.Errorf("(-want +got):\n%s", diff)
	}
}

func TestCheckConnectionsErrors(t *testing.T) {
	_, err := server(&fakeConnections{}).CheckConnections(context.Background(), &connectorv1.CheckConnectionsRequest{UserId: "me"})
	if status.Code(err) != codes.InvalidArgument {
		t.Errorf("a user that is not a UUID: %v", err)
	}
	_, err = server(&fakeConnections{err: errors.New("boom")}).CheckConnections(context.Background(), &connectorv1.CheckConnectionsRequest{UserId: uuid.NewV7().String()})
	if status.Code(err) != codes.Internal {
		t.Errorf("an unexpected error: %v", err)
	}
}
