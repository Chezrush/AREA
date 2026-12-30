// Package grpcx provides the gRPC server and client shared by the services, already equipped with
// OpenTelemetry traces, request identifiers, logging and panic recovery.
package grpcx

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"strings"
	"time"

	"github.com/getsentry/sentry-go"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"

	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

// NewServer returns a gRPC server with the shared interceptors.
func NewServer(logger *slog.Logger, opts ...grpc.ServerOption) *grpc.Server {
	base := []grpc.ServerOption{ //nolint:prealloc // a literal of three options, extended once
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
		grpc.ChainUnaryInterceptor(
			requestid.UnaryServerInterceptor(),
			unaryLogging(logger),
			unaryRecovery(logger),
		),
		grpc.ChainStreamInterceptor(
			requestid.StreamServerInterceptor(),
			streamRecovery(logger),
		),
	}
	return grpc.NewServer(append(base, opts...)...)
}

// NewClient returns a gRPC connection to an internal service. The connection is lazy: it opens on
// the first call and recovers by itself when the service restarts.
//
// The transport is not encrypted: the traffic stays inside the private network of Compose, and will
// go through the mTLS of the service mesh in Kubernetes (ADR 0011).
func NewClient(addr string, opts ...grpc.DialOption) (*grpc.ClientConn, error) {
	base := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
		grpc.WithChainUnaryInterceptor(requestid.UnaryClientInterceptor()),
	}
	conn, err := grpc.NewClient(addr, append(base, opts...)...)
	if err != nil {
		return nil, fmt.Errorf("gRPC client to %s: %w", addr, err)
	}
	return conn, nil
}

// Probe asks the gRPC health service at addr. It is the Docker healthcheck
// (`<service> -healthcheck`), with no extra tool in the image.
func Probe(ctx context.Context, addr string, timeout time.Duration) error {
	conn, err := NewClient(LocalAddr(addr))
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	resp, err := healthpb.NewHealthClient(conn).Check(ctx, &healthpb.HealthCheckRequest{})
	if err != nil {
		return fmt.Errorf("health check: %w", err)
	}
	if resp.GetStatus() != healthpb.HealthCheckResponse_SERVING {
		return fmt.Errorf("health check: status %s", resp.GetStatus())
	}
	return nil
}

// LocalAddr turns a listen address (":50051", "0.0.0.0:50051") into an address reachable from the
// same machine ("localhost:50051").
func LocalAddr(listen string) string {
	host, port, err := net.SplitHostPort(listen)
	if err != nil {
		return listen
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "localhost"
	}
	return net.JoinHostPort(host, port)
}

// DatabaseHealthService is the name under which the health service of a process with a database says
// whether it reaches it. The empty name stays the liveness of the process.
const DatabaseHealthService = "database"

const healthMethodPrefix = "/grpc.health.v1.Health/"

// unaryLogging logs every call. Health checks are very frequent: they are logged at the Debug level
// so that they do not drown the rest.
func unaryLogging(logger *slog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		level := slog.LevelInfo
		if strings.HasPrefix(info.FullMethod, healthMethodPrefix) {
			level = slog.LevelDebug
		}
		code := status.Code(err)
		if code == codes.Internal || code == codes.Unknown {
			level = slog.LevelError
		}
		logger.Log(ctx, level, "gRPC call",
			slog.String("method", info.FullMethod),
			slog.String("code", code.String()),
			slog.Float64("duration_ms", float64(time.Since(start).Microseconds())/1000),
		)
		return resp, err
	}
}

// unaryRecovery turns a panic into an Internal error, without showing its content to the caller,
// and reports it to error tracking.
func unaryRecovery(logger *slog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		defer func() {
			if r := recover(); r != nil {
				err = recovered(ctx, logger, info.FullMethod, r)
			}
		}()
		return handler(ctx, req)
	}
}

func streamRecovery(logger *slog.Logger) grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) (err error) {
		defer func() {
			if r := recover(); r != nil {
				err = recovered(ss.Context(), logger, info.FullMethod, r)
			}
		}()
		return handler(srv, ss)
	}
}

func recovered(ctx context.Context, logger *slog.Logger, method string, r any) error {
	sentry.CurrentHub().Clone().RecoverWithContext(ctx, r)
	logger.ErrorContext(ctx, "panic in a gRPC call", slog.String("method", method), slog.Any("panic", r))
	return status.Error(codes.Internal, "internal error")
}
