package service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	"github.com/Chezrush/AREA/server/internal/platform/grpcx"
)

// healthServer adds the database to the standard health service. The empty name, which Docker probes,
// does not depend on it: a database outage must not mark every container unhealthy.
type healthServer struct {
	*health.Server
	database *pgxpool.Pool // nil when the service has no database
	logger   *slog.Logger
}

// Check pings the database when it is asked about it, so the answer is as fresh as the request. The
// cause of a failure is logged and never returned: /health is public. A caller that gave up, possibly
// while another one held the single connection, is no proof of an outage and is not a warning.
func (h healthServer) Check(ctx context.Context, req *healthpb.HealthCheckRequest) (*healthpb.HealthCheckResponse, error) {
	if h.database == nil || req.GetService() != grpcx.DatabaseHealthService {
		return h.Server.Check(ctx, req)
	}
	if err := h.database.Ping(ctx); err != nil {
		if ctx.Err() != nil {
			h.logger.DebugContext(ctx, "database ping abandoned", slog.Any("error", err))
		} else {
			h.logger.WarnContext(ctx, "database unreachable", slog.Any("error", err))
		}
		return &healthpb.HealthCheckResponse{Status: healthpb.HealthCheckResponse_NOT_SERVING}, nil
	}
	return &healthpb.HealthCheckResponse{Status: healthpb.HealthCheckResponse_SERVING}, nil
}

// healthPool is the connection behind healthServer. It is apart from the pool of the service, so
// that a busy service is not reported as cut from its database, and it holds one connection at most,
// so that calls to the public /health cannot multiply them.
func healthPool(ctx context.Context, url string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("read the database URL: %w", err)
	}
	cfg.MaxConns = 1
	// Without it, an attempt to reach a silent host keeps the only slot after its request gave up.
	cfg.ConnConfig.ConnectTimeout = probeTimeout
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("open the health pool: %w", err)
	}
	return pool, nil
}
