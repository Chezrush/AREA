package authtoken_test

import (
	"bytes"
	"context"
	"log/slog"
	"net"
	"strings"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	"github.com/Chezrush/AREA/server/internal/platform/authtoken"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
)

// engine records the user of the calls it receives.
type engine struct {
	enginev1.UnimplementedEngineServiceServer
	users []string
}

func (e *engine) GetRun(ctx context.Context, _ *enginev1.GetRunRequest) (*enginev1.GetRunResponse, error) {
	id, _ := authtoken.User(ctx)
	e.users = append(e.users, id)
	return &enginev1.GetRunResponse{}, nil
}

func (e *engine) SetHook(context.Context, *enginev1.SetHookRequest) (*enginev1.SetHookResponse, error) {
	return &enginev1.SetHookResponse{}, nil
}

// serve starts a guarded server and returns a way to connect to it.
func serve(t *testing.T, verifier *authtoken.Verifier, logs *bytes.Buffer, service *engine) func(...grpc.DialOption) *grpc.ClientConn {
	t.Helper()
	guard := authtoken.Guard{
		Verifier:  verifier,
		Domain:    "area.engine",
		Anonymous: []string{enginev1.EngineService_SetHook_FullMethodName},
		Logger:    slog.New(slog.NewTextHandler(logs, nil)),
	}
	srv := grpc.NewServer(guard.ServerOptions()...)
	enginev1.RegisterEngineServiceServer(srv, service)
	healthpb.RegisterHealthServer(srv, health.NewServer())
	lis, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)
	return func(opts ...grpc.DialOption) *grpc.ClientConn {
		conn, err := grpc.NewClient(lis.Addr().String(), append(opts, grpc.WithTransportCredentials(insecure.NewCredentials()))...)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = conn.Close() })
		return conn
	}
}

func TestACallWithAValidTokenCarriesItsUser(t *testing.T) {
	issuer, verifier := pair(t, clock.NewFake(start))
	service := &engine{}
	dial := serve(t, verifier, &bytes.Buffer{}, service)
	client := enginev1.NewEngineServiceClient(dial(grpc.WithChainUnaryInterceptor(issuer.UnaryClientInterceptor())))

	if _, err := client.GetRun(authtoken.WithUser(t.Context(), user), &enginev1.GetRunRequest{}); err != nil {
		t.Fatal(err)
	}
	if len(service.users) != 1 || service.users[0] != user {
		t.Fatalf("users of the calls: %q", service.users)
	}
}

func TestACallWithoutAValidTokenIsRefused(t *testing.T) {
	now := clock.NewFake(start)
	issuer, verifier := pair(t, now)
	stranger, _ := pair(t, now)
	stale := issuer.Issue(user)
	now.Advance(authtoken.Lifetime)

	logs := &bytes.Buffer{}
	service := &engine{}
	client := enginev1.NewEngineServiceClient(serve(t, verifier, logs, service)())

	for name, values := range map[string][]string{
		"no token":       nil,
		"too old":        {"Bearer " + stale},
		"another key":    {"Bearer " + stranger.Issue(user)},
		"no scheme":      {issuer.Issue(user)},
		"two tokens":     {"Bearer " + issuer.Issue(user), "Bearer " + issuer.Issue(user)},
		"session cookie": {"Bearer session-secret"},
	} {
		t.Run(name, func(t *testing.T) {
			ctx := t.Context()
			for _, v := range values {
				ctx = metadata.AppendToOutgoingContext(ctx, "authorization", v)
			}
			_, err := client.GetRun(ctx, &enginev1.GetRunRequest{})
			if status.Code(err) != codes.Unauthenticated {
				t.Fatalf("GetRun() = %v", err)
			}
		})
	}
	if len(service.users) != 0 {
		t.Fatalf("the handler ran for %q", service.users)
	}
	if strings.Contains(logs.String(), stale) || strings.Contains(logs.String(), "session-secret") {
		t.Fatalf("a token is in the logs: %s", logs)
	}
}

func TestAnonymousMethodsAndHealthNeedNoToken(t *testing.T) {
	_, verifier := pair(t, clock.NewFake(start))
	conn := serve(t, verifier, &bytes.Buffer{}, &engine{})()

	if _, err := enginev1.NewEngineServiceClient(conn).SetHook(t.Context(), &enginev1.SetHookRequest{}); err != nil {
		t.Errorf("SetHook: %v", err)
	}
	if _, err := healthpb.NewHealthClient(conn).Check(t.Context(), &healthpb.HealthCheckRequest{}); err != nil {
		t.Errorf("health Check: %v", err)
	}
	// ListRuns is not declared anonymous: protected although not implemented.
	_, err := enginev1.NewEngineServiceClient(conn).ListRuns(t.Context(), &enginev1.ListRunsRequest{})
	if status.Code(err) != codes.Unauthenticated {
		t.Errorf("ListRuns: %v", err)
	}
}
