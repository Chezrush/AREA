// Commande identity : service gRPC des comptes, de l'authentification et des sessions
// (SEC-AUTH, SEC-GDPR).
//
// Pour l'instant, il expose seulement le service de santé standard grpc.health.v1 : c'est le
// service de référence sur lequel les autres (connector, workflow, engine) se calquent.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"

	"github.com/Chezrush/AREA/server/internal/platform/config"
	"github.com/Chezrush/AREA/server/internal/platform/errortracking"
	"github.com/Chezrush/AREA/server/internal/platform/grpcx"
	"github.com/Chezrush/AREA/server/internal/platform/logging"
	"github.com/Chezrush/AREA/server/internal/platform/telemetry"
)

const serviceName = "identity"

// Renseignés à la compilation (-ldflags "-X main.version=... -X main.commit=...").
var (
	version = "dev"
	commit  = "none"
)

// Config est la configuration du service, lue dans les variables IDENTITY_* (voir .env.example).
type Config struct {
	GRPCAddr        string        `env:"GRPC_ADDR"        envDefault:":50051"`
	GRPCReflection  bool          `env:"GRPC_REFLECTION"  envDefault:"false"`
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"10s"`
	LogLevel        slog.Level    `env:"LOG_LEVEL"        envDefault:"info"`
	Environment     string        `env:"ENVIRONMENT"      envDefault:"development"`
	SentryDSN       string        `env:"SENTRY_DSN"`
}

func main() {
	healthcheck := flag.Bool("healthcheck", false, "vérifie que le service est opérationnel, puis quitte (healthcheck Docker)")
	flag.Parse()

	cfg, err := config.Load[Config]("IDENTITY_")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if *healthcheck {
		if err := grpcx.Probe(context.Background(), cfg.GRPCAddr, 3*time.Second); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if err := run(cfg); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(cfg Config) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	shutdownTelemetry, err := telemetry.Setup(ctx, serviceName, version)
	if err != nil {
		return err
	}
	logger := logging.New(os.Stdout, serviceName, cfg.LogLevel, telemetry.Enabled())
	flushErrors, err := errortracking.Init(cfg.SentryDSN, cfg.Environment, serviceName+"@"+version)
	if err != nil {
		return err
	}
	defer flushErrors()

	srv := grpcx.NewServer(logger)
	healthSrv := health.NewServer()
	healthpb.RegisterHealthServer(srv, healthSrv)
	if cfg.GRPCReflection {
		// Permet à grpcurl ou Postman de découvrir les méthodes. À laisser désactivé hors développement.
		reflection.Register(srv)
	}

	lis, err := (&net.ListenConfig{}).Listen(ctx, "tcp", cfg.GRPCAddr)
	if err != nil {
		return fmt.Errorf("écoute sur %s: %w", cfg.GRPCAddr, err)
	}

	serveErr := make(chan error, 1)
	go func() {
		logger.Info("identity démarré", slog.String("addr", cfg.GRPCAddr), slog.String("version", version), slog.String("commit", commit))
		serveErr <- srv.Serve(lis)
	}()
	healthSrv.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)

	select {
	case err := <-serveErr:
		return fmt.Errorf("serveur gRPC: %w", err)
	case <-ctx.Done():
	}

	// Annonce l'arrêt aux clients (statut NOT_SERVING), puis laisse les appels en cours se
	// terminer dans la limite du délai d'arrêt.
	logger.Info("arrêt d'identity")
	healthSrv.Shutdown()
	stopped := make(chan struct{})
	go func() {
		srv.GracefulStop()
		close(stopped)
	}()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	select {
	case <-stopped:
	case <-shutdownCtx.Done():
		logger.Warn("appels encore en cours à l'expiration du délai d'arrêt")
		srv.Stop()
	}
	return shutdownTelemetry(shutdownCtx)
}
