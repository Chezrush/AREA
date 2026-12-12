// Package service is the common entry point of the internal gRPC services: configuration,
// observability, health service, graceful shutdown, healthcheck and migrate commands.
package service

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"

	"github.com/Chezrush/AREA/server/internal/platform/config"
	"github.com/Chezrush/AREA/server/internal/platform/errortracking"
	"github.com/Chezrush/AREA/server/internal/platform/grpcx"
	"github.com/Chezrush/AREA/server/internal/platform/logging"
	"github.com/Chezrush/AREA/server/internal/platform/migrate"
	"github.com/Chezrush/AREA/server/internal/platform/telemetry"
)

const (
	migrateCommand = "migrate"
	probeTimeout   = 3 * time.Second
)

// Config is the configuration shared by the services, read from <PREFIX>_* variables.
type Config struct {
	GRPCAddr        string        `env:"GRPC_ADDR"        envDefault:":50051"`
	GRPCReflection  bool          `env:"GRPC_REFLECTION"  envDefault:"false"`
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"10s"`
	LogLevel        slog.Level    `env:"LOG_LEVEL"        envDefault:"info"`
	Environment     string        `env:"ENVIRONMENT"      envDefault:"development"`
	SentryDSN       string        `env:"SENTRY_DSN"`
	// DatabaseURL carries the role of this service only. It is secret.
	DatabaseURL string `env:"DATABASE_URL"`
}

// Spec describes one service binary.
type Spec struct {
	Name      string // "identity"
	EnvPrefix string // "IDENTITY_"
	// Modes lists the mutually exclusive ways to run the binary. Empty for a single-mode service.
	Modes      []string
	Migrations fs.FS // nil while the service has no table
	Version    string
	Commit     string
}

// Main runs the command given on the command line and exits with a non-zero status on failure.
func Main(spec Spec) {
	if err := execute(spec, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func execute(spec Spec, args []string) error {
	flags := flag.NewFlagSet(spec.Name, flag.ContinueOnError)
	healthcheck := flags.Bool("healthcheck", false, "check that the service is serving, then exit")
	if err := flags.Parse(args); err != nil {
		return err
	}
	cfg, err := config.Load[Config](spec.EnvPrefix)
	if err != nil {
		return err
	}
	if *healthcheck {
		return grpcx.Probe(context.Background(), cfg.GRPCAddr, probeTimeout)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	command := flags.Arg(0)
	if command == migrateCommand {
		logger := logging.New(os.Stdout, spec.Name, cfg.LogLevel, false)
		return migrate.Up(ctx, cfg.DatabaseURL, spec.Migrations, logger)
	}
	name, err := instanceName(spec, command)
	if err != nil {
		return err
	}
	return serve(ctx.Done(), name, spec, cfg)
}

// instanceName is the name under which a running process appears in logs and traces.
func instanceName(spec Spec, mode string) (string, error) {
	if len(spec.Modes) == 0 {
		if mode != "" {
			return "", fmt.Errorf("%s: unknown command %q", spec.Name, mode)
		}
		return spec.Name, nil
	}
	if !slices.Contains(spec.Modes, mode) {
		return "", fmt.Errorf("%s: unknown mode %q, expected one of %s", spec.Name, mode, strings.Join(spec.Modes, ", "))
	}
	return spec.Name + "-" + mode, nil
}

// serve runs the gRPC server until stop is closed.
func serve(stop <-chan struct{}, name string, spec Spec, cfg Config) error {
	ctx := context.Background()
	shutdownTelemetry, err := telemetry.Setup(ctx, name, spec.Version)
	if err != nil {
		return err
	}
	logger := logging.New(os.Stdout, name, cfg.LogLevel, telemetry.Enabled())
	flushErrors, err := errortracking.Init(cfg.SentryDSN, cfg.Environment, name+"@"+spec.Version)
	if err != nil {
		return err
	}
	defer flushErrors()

	srv := grpcx.NewServer(logger)
	healthSrv := health.NewServer()
	healthpb.RegisterHealthServer(srv, healthSrv)
	if cfg.GRPCReflection {
		// Lets grpcurl or Postman discover the methods. Development only.
		reflection.Register(srv)
	}

	lis, err := (&net.ListenConfig{}).Listen(ctx, "tcp", cfg.GRPCAddr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", cfg.GRPCAddr, err)
	}

	serveErr := make(chan error, 1)
	go func() {
		logger.Info("service started", slog.String("addr", cfg.GRPCAddr), slog.String("version", spec.Version), slog.String("commit", spec.Commit))
		err := srv.Serve(lis)
		// A stop requested before Serve was reached is still a normal stop.
		if errors.Is(err, grpc.ErrServerStopped) {
			err = nil
		}
		serveErr <- err
	}()
	healthSrv.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)

	select {
	case err := <-serveErr:
		return fmt.Errorf("gRPC server: %w", err)
	case <-stop:
	}

	// Announces NOT_SERVING first, then lets in-flight calls finish within the shutdown timeout.
	logger.Info("service stopping")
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
		logger.Warn("calls still running when the shutdown timeout expired")
		srv.Stop()
	}
	err = <-serveErr
	// An unreachable collector must not turn a requested stop into a failure.
	if flushErr := shutdownTelemetry(); flushErr != nil {
		logger.Warn("telemetry flush failed", slog.Any("error", flushErr))
	}
	return err
}
