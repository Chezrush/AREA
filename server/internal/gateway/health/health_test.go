package health_test

import (
	"context"
	"net"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	grpchealth "google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	"github.com/Chezrush/AREA/server/internal/gateway/health"
	"github.com/Chezrush/AREA/server/internal/platform/grpcx"
)

// startHealthServer runs a real in-memory gRPC health server and returns a client.
func startHealthServer(t *testing.T, status healthpb.HealthCheckResponse_ServingStatus) healthpb.HealthClient {
	t.Helper()
	hs := grpchealth.NewServer()
	hs.SetServingStatus("", status)
	return serveHealth(t, hs)
}

// startServiceWithDatabase serves as a service that says database of its database.
func startServiceWithDatabase(t *testing.T, database healthpb.HealthCheckResponse_ServingStatus) healthpb.HealthClient {
	t.Helper()
	hs := grpchealth.NewServer()
	hs.SetServingStatus(grpcx.DatabaseHealthService, database)
	return serveHealth(t, hs)
}

func serveHealth(t *testing.T, hs *grpchealth.Server) healthpb.HealthClient {
	t.Helper()
	lis := bufconn.Listen(1 << 20)
	srv := grpc.NewServer()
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

// slowClient stands for a service that never answers before the deadline.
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
		t.Fatalf("want OK, got %+v", r)
	}
	if _, listed := r.Checks[health.DatabaseName]; listed {
		t.Fatalf("no service has a database, got %+v", r)
	}
}

func TestCheckNotServing(t *testing.T) {
	c := health.NewChecker(time.Second,
		health.Dependency{Name: "identity", Client: startHealthServer(t, healthpb.HealthCheckResponse_NOT_SERVING)},
	)
	r := c.Check(t.Context())
	if r.OK || r.Checks["identity"].Err == "" {
		t.Fatalf("want a failure with its cause, got %+v", r)
	}
}

// A slow service holds back neither the answer past the deadline nor the check of the others.
func TestCheckSlowDependencyIsBounded(t *testing.T) {
	timeout := 100 * time.Millisecond
	c := health.NewChecker(timeout,
		health.Dependency{Name: "slow", Client: slowClient{}},
		health.Dependency{Name: "identity", Client: startHealthServer(t, healthpb.HealthCheckResponse_SERVING)},
	)
	start := time.Now()
	r := c.Check(t.Context())
	if elapsed := time.Since(start); elapsed > 5*timeout {
		t.Fatalf("the check took %s, the deadline is %s", elapsed, timeout)
	}
	if r.OK || r.Checks["slow"].OK || !r.Checks["identity"].OK {
		t.Fatalf("want slow failed and identity OK, got %+v", r)
	}
}

const (
	serving    = healthpb.HealthCheckResponse_SERVING
	notServing = healthpb.HealthCheckResponse_NOT_SERVING
)

func withDatabase(name string, client healthpb.HealthClient) health.Dependency {
	return health.Dependency{Name: name, Client: client, Database: true}
}

// silentDatabase serves, but never answers about its database.
type silentDatabase struct{ healthpb.HealthClient }

func (s silentDatabase) Check(ctx context.Context, req *healthpb.HealthCheckRequest, opts ...grpc.CallOption) (*healthpb.HealthCheckResponse, error) {
	if req.GetService() == grpcx.DatabaseHealthService {
		<-ctx.Done()
		return nil, status.FromContextError(ctx.Err()).Err()
	}
	return s.HealthClient.Check(ctx, req, opts...)
}

// leakingClient fails with a message that must not reach the report.
type leakingClient struct{ healthpb.HealthClient }

func (leakingClient) Check(context.Context, *healthpb.HealthCheckRequest, ...grpc.CallOption) (*healthpb.HealthCheckResponse, error) {
	return nil, status.Error(codes.Internal, "postgres://engine:password@postgres\ngoroutine 1 [running]:")
}

func TestCheckDatabase(t *testing.T) {
	up := func(t *testing.T) healthpb.HealthClient {
		t.Helper()
		return startServiceWithDatabase(t, serving)
	}
	cut := func(t *testing.T) healthpb.HealthClient {
		t.Helper()
		return startServiceWithDatabase(t, notServing)
	}
	down := func(t *testing.T) healthpb.HealthClient {
		t.Helper()
		return startHealthServer(t, notServing)
	}
	silent := func(t *testing.T) healthpb.HealthClient {
		t.Helper()
		return silentDatabase{startServiceWithDatabase(t, serving)}
	}
	// A service that does not know the question, as one without DATABASE_URL.
	mute := func(t *testing.T) healthpb.HealthClient {
		t.Helper()
		return startHealthServer(t, serving)
	}

	tests := []struct {
		name     string
		services []func(*testing.T) healthpb.HealthClient
		ok       bool
		err      string
	}{
		{name: "reached by every service", services: []func(*testing.T) healthpb.HealthClient{up, up}, ok: true},
		{name: "not reached by one service", services: []func(*testing.T) healthpb.HealthClient{up, cut}, err: "NOT_SERVING"},
		{name: "not reached by any service", services: []func(*testing.T) healthpb.HealthClient{cut, cut}, err: "NOT_SERVING"},
		{name: "a service that is down says nothing of it", services: []func(*testing.T) healthpb.HealthClient{down, up}, ok: true},
		{name: "unknown when no service serves", services: []func(*testing.T) healthpb.HealthClient{down, down}, err: "UNKNOWN"},
		{name: "a database that does not answer", services: []func(*testing.T) healthpb.HealthClient{silent}, err: "DeadlineExceeded"},
		{name: "a service that cannot tell", services: []func(*testing.T) healthpb.HealthClient{mute}, err: "NotFound"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			deps := make([]health.Dependency, len(tt.services))
			for i, start := range tt.services {
				deps[i] = withDatabase(string(rune('a'+i)), start(t))
			}
			r := health.NewChecker(300*time.Millisecond, deps...).Check(t.Context())
			got, listed := r.Checks[health.DatabaseName]
			if !listed || got.OK != tt.ok || got.Err != tt.err {
				t.Fatalf("database = %+v (listed %t), want ok %t, error %q", got, listed, tt.ok, tt.err)
			}
			if len(r.Checks) != len(deps)+1 {
				t.Fatalf("want one entry per service and one for the database, got %+v", r)
			}
		})
	}
}

func TestCheckFailsWhenOnlyTheDatabaseDoes(t *testing.T) {
	r := health.NewChecker(time.Second, withDatabase("identity", startServiceWithDatabase(t, notServing))).Check(t.Context())
	if r.OK || !r.Checks["identity"].OK {
		t.Fatalf("want identity OK and an overall failure, got %+v", r)
	}
}

func TestCheckAnswersWithinOneSecondWhateverTheConfiguration(t *testing.T) {
	c := health.NewChecker(time.Minute,
		health.Dependency{Name: "slow", Client: slowClient{}, Database: true},
		health.Dependency{Name: "slower", Client: slowClient{}, Database: true},
	)
	start := time.Now()
	r := c.Check(t.Context())
	if elapsed := time.Since(start); elapsed >= time.Second {
		t.Fatalf("the check took %s", elapsed)
	}
	if r.OK {
		t.Fatalf("want a failure, got %+v", r)
	}
}

func TestCheckKeepsOnlyTheCodeOfAnError(t *testing.T) {
	r := health.NewChecker(time.Second, withDatabase("engine", leakingClient{})).Check(t.Context())
	if got := r.Checks["engine"].Err; got != "Internal" {
		t.Fatalf("error = %q", got)
	}
	if got := r.Checks[health.DatabaseName].Err; got != "UNKNOWN" {
		t.Fatalf("database error = %q", got)
	}
}
