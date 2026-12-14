// Package grpcx fournit le serveur et le client gRPC communs aux services, déjà équipés :
// traces OpenTelemetry, identifiant de requête, journalisation, récupération des panics.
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

// NewServer crée un serveur gRPC équipé des intercepteurs communs.
func NewServer(logger *slog.Logger, opts ...grpc.ServerOption) *grpc.Server {
	base := []grpc.ServerOption{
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

// NewClient crée une connexion gRPC vers un service interne. La connexion est paresseuse : elle
// s'établit au premier appel et se rétablit seule si le service redémarre.
//
// Le transport n'est pas chiffré : le trafic reste dans le réseau privé de Compose, puis passera
// par le mTLS du service mesh en Kubernetes (ADR 0011).
func NewClient(addr string, opts ...grpc.DialOption) (*grpc.ClientConn, error) {
	base := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
		grpc.WithChainUnaryInterceptor(requestid.UnaryClientInterceptor()),
	}
	conn, err := grpc.NewClient(addr, append(base, opts...)...)
	if err != nil {
		return nil, fmt.Errorf("client gRPC vers %s: %w", addr, err)
	}
	return conn, nil
}

// Probe interroge le service de santé gRPC à l'adresse addr. Elle sert de healthcheck Docker
// (`<service> -healthcheck`), sans outil supplémentaire dans l'image.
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
		return fmt.Errorf("vérification de santé: %w", err)
	}
	if resp.GetStatus() != healthpb.HealthCheckResponse_SERVING {
		return fmt.Errorf("vérification de santé: statut %s", resp.GetStatus())
	}
	return nil
}

// LocalAddr transforme une adresse d'écoute (":50051", "0.0.0.0:50051") en adresse joignable
// depuis la même machine ("localhost:50051").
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

// unaryLogging journalise chaque appel. Les vérifications de santé, très fréquentes, sont
// journalisées au niveau Debug pour ne pas noyer les journaux.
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
		logger.Log(ctx, level, "appel gRPC",
			slog.String("method", info.FullMethod),
			slog.String("code", code.String()),
			slog.Float64("duration_ms", float64(time.Since(start).Microseconds())/1000),
		)
		return resp, err
	}
}

// unaryRecovery transforme un panic en erreur Internal, sans divulguer son contenu à l'appelant,
// et le signale au suivi des erreurs.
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
	logger.ErrorContext(ctx, "panic dans un appel gRPC", slog.String("method", method), slog.Any("panic", r))
	return status.Error(codes.Internal, "erreur interne")
}
