package grpcapi_test

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"log/slog"
	"net"
	"slices"
	"testing"
	"uuid"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	"github.com/Chezrush/AREA/server/internal/connector/grpcapi"
	"github.com/Chezrush/AREA/server/internal/platform/authtoken"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
)

// Every method is called through the guard of production, as its caller does: a
// new method has to say here whether it needs the token of a user.
func TestWhichMethodsNeedAUser(t *testing.T) {
	forAUser := []string{
		"ListConnections", "GetConnection", "DeleteConnection", "StartConnection",
		"CompleteConnection", "FinishConnection", "ListOptions",
	}
	key := ed25519.NewKeyFromSeed(bytes.Repeat([]byte{7}, ed25519.SeedSize))
	issuer, err := authtoken.NewIssuer(base64.StdEncoding.EncodeToString(key.Seed()), "test", clock.System{})
	if err != nil {
		t.Fatal(err)
	}
	public := key[ed25519.SeedSize:]
	verifier, err := authtoken.NewVerifier(base64.StdEncoding.EncodeToString(public), "test", clock.System{})
	if err != nil {
		t.Fatal(err)
	}
	guard := authtoken.Guard{Verifier: verifier, Domain: "area.connector", Anonymous: grpcapi.AnonymousMethods(), Logger: slog.New(slog.DiscardHandler)}
	srv := grpc.NewServer(guard.ServerOptions()...)
	connectorv1.RegisterConnectorServiceServer(srv, runServer(&fakeRunner{}))
	lis, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)
	conn, err := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithChainUnaryInterceptor(issuer.UnaryClientInterceptor()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	signedIn := authtoken.WithUser(t.Context(), uuid.NewV7().String())
	for _, method := range connectorv1.ConnectorService_ServiceDesc.Methods {
		full := "/" + connectorv1.ConnectorService_ServiceDesc.ServiceName + "/" + method.MethodName
		needsUser := slices.Contains(forAUser, method.MethodName)
		err := conn.Invoke(t.Context(), full, &emptypb.Empty{}, &emptypb.Empty{})
		if refused := status.Code(err) == codes.Unauthenticated; refused != needsUser {
			t.Errorf("%s without a user: %v", method.MethodName, err)
		}
		if err := conn.Invoke(signedIn, full, &emptypb.Empty{}, &emptypb.Empty{}); status.Code(err) == codes.Unauthenticated {
			t.Errorf("%s for a user: %v", method.MethodName, err)
		}
	}
}
