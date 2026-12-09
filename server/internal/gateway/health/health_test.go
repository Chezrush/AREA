package health_test

import (
	"context"
	"net"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	grpchealth "google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/test/bufconn"

	"github.com/Chezrush/AREA/server/internal/gateway/health"
)

// startHealthServer lance un vrai serveur gRPC de santé en mémoire et renvoie un client.
func startHealthServer(t *testing.T, status healthpb.HealthCheckResponse_ServingStatus) healthpb.HealthClient {
	t.Helper()
	lis := bufconn.Listen(1 << 20)
	srv := grpc.NewServer()
	hs := grpchealth.NewServer()
	hs.SetServingStatus("", status)
	healthpb.RegisterHealthServer(srv, hs)
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)

	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return healthpb.NewHealthClient(conn)
}

// slowClient simule un service qui ne répond jamais avant l'expiration du délai.
type slowClient struct{ healthpb.HealthClient }

func (slowClient) Check(ctx context.Context, _ *healthpb.HealthCheckRequest, _ ...grpc.CallOption) (*healthpb.HealthCheckResponse, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}

func TestCheckAllServing(t *testing.T) {
	c := health.NewChecker(time.Second,
		health.Dependency{Name: "identity", Client: startHealthServer(t, healthpb.HealthCheckResponse_SERVING)},
	)
	r := c.Check(t.Context())
	if !r.OK || !r.Checks["identity"].OK {
		t.Fatalf("attendu OK, obtenu %+v", r)
	}
}

func TestCheckNotServing(t *testing.T) {
	c := health.NewChecker(time.Second,
		health.Dependency{Name: "identity", Client: startHealthServer(t, healthpb.HealthCheckResponse_NOT_SERVING)},
	)
	r := c.Check(t.Context())
	if r.OK || r.Checks["identity"].Err == "" {
		t.Fatalf("attendu un échec avec sa cause, obtenu %+v", r)
	}
}

// Un service lent ne bloque ni la réponse au-delà du délai, ni la vérification des autres.
func TestCheckSlowDependencyIsBounded(t *testing.T) {
	timeout := 100 * time.Millisecond
	c := health.NewChecker(timeout,
		health.Dependency{Name: "slow", Client: slowClient{}},
		health.Dependency{Name: "identity", Client: startHealthServer(t, healthpb.HealthCheckResponse_SERVING)},
	)
	start := time.Now()
	r := c.Check(t.Context())
	if elapsed := time.Since(start); elapsed > 5*timeout {
		t.Fatalf("la vérification a pris %s, délai maximal %s", elapsed, timeout)
	}
	if r.OK || r.Checks["slow"].OK || !r.Checks["identity"].OK {
		t.Fatalf("attendu slow en échec et identity OK, obtenu %+v", r)
	}
}
