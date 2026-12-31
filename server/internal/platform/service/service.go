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

	"github.com/Chezrush/AREA/server/internal/platform/authtoken"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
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
	// GatewayPublicKey verifies the internal tokens: Ed25519, in base64.
	GatewayPublicKey string `env:"GATEWAY_PUBLIC_KEY"`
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
	// AnonymousMethods lists the gRPC methods callable without the token of
	// gateway, by full name. Every other method requires it.
	AnonymousMethods []string
	// Setup prepares the mode before the gRPC server starts. Nil: the service only serves health.
	Setup func(ctx context.Context, rt Runtime) (Process, error)
}

// Runtime is what a mode receives from the service.
type Runtime struct {
	Mode            string // "" for a single-mode service
	EnvPrefix       string
	DatabaseURL     string
	ShutdownTimeout time.Duration
	Logger          *slog.Logger
	GRPC            *grpc.Server // register services here, during Setup only
}

// Process is the background work of a mode. Run returns once its context is
// cancelled; returning earlier stops the service. Close releases what Setup opened.
type Process struct {
	Run   func(ctx context.Context) error
	Close func()
}

// Main runs the command given on the command line and exits with a non-zero status on failure.
func Main(spec Spec) {
	if err := execute(spec, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1) //nolint:revive // deep-exit: Main is what each main() calls
	}
}

func execute(spec Spec, args []string) error {
	flags := flag.NewFlagSet(spec.Name, flag.ContinueOnError)
	healthcheck := flags.Bool("healthcheck", false, "check that the service is serving, then exit")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("read the command line: %w", err)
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
	return serve(ctx.Done(), name, command, spec, cfg)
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
func serve(stop <-chan struct{}, name, mode string, spec Spec, cfg Config) error {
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

	srv, err := newServer(logger, name, spec, cfg)
	if err != nil {
		return err
	}

	proc, err := setupMode(ctx, spec, Runtime{Mode: mode, EnvPrefix: spec.EnvPrefix, DatabaseURL: cfg.DatabaseURL, ShutdownTimeout: cfg.ShutdownTimeout, Logger: logger, GRPC: srv})
	if err != nil {
		return fmt.Errorf("%s: setup: %w", name, err)
	}
	if proc.Close != nil {
		defer proc.Close()
	}
	healthSrv, closeHealth, err := registerHealth(ctx, srv, logger, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("%s: database health check: %w", name, err)
	}
	defer closeHealth()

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

	work := startBackground(proc.Run)
	defer work.cancel()

	var procErr error
	select {
	case err := <-serveErr:
		return errors.Join(fmt.Errorf("gRPC server: %w", err), work.stop())
	case procErr = <-work.done:
		if procErr == nil {
			procErr = errors.New("ended before the service was stopped")
		}
		procErr = fmt.Errorf("%s: background work: %w", name, procErr)
		logger.Error("background work ended", slog.Any("error", procErr))
	case <-stop:
	}

	// Announces NOT_SERVING first, stops the background work, then lets in-flight calls finish
	// within the shutdown timeout.
	logger.Info("service stopping")
	healthSrv.Shutdown()
	if procErr == nil {
		procErr = work.stop()
	}
	stopServer(srv, logger, cfg.ShutdownTimeout)
	err = errors.Join(procErr, <-serveErr)
	// An unreachable collector must not turn a requested stop into a failure.
	if flushErr := shutdownTelemetry(); flushErr != nil {
		logger.Warn("telemetry flush failed", slog.Any("error", flushErr))
	}
	return err
}

// newServer builds the gRPC server, which requires the token of gateway.
func newServer(logger *slog.Logger, name string, spec Spec, cfg Config) (*grpc.Server, error) {
	verifier, err := authtoken.NewVerifier(cfg.GatewayPublicKey, cfg.Environment, clock.System{})
	if err != nil {
		return nil, fmt.Errorf("%s: %sGATEWAY_PUBLIC_KEY: %w", name, spec.EnvPrefix, err)
	}
	guard := authtoken.Guard{Verifier: verifier, Domain: "area." + spec.Name, Anonymous: spec.AnonymousMethods, Logger: logger}
	srv := grpcx.NewServer(logger, guard.ServerOptions()...)
	if cfg.GRPCReflection {
		// Lets grpcurl or Postman discover the methods. Development only.
		reflection.Register(srv)
	}
	return srv, nil
}

// setupMode prepares the mode; a service without Setup only serves health.
func setupMode(ctx context.Context, spec Spec, rt Runtime) (Process, error) {
	if spec.Setup == nil {
		return Process{}, nil
	}
	return spec.Setup(ctx, rt)
}

// registerHealth adds the health service, which also pings the database when the
// service has one. The function returned closes what it opened.
func registerHealth(ctx context.Context, srv *grpc.Server, logger *slog.Logger, databaseURL string) (*health.Server, func(), error) {
	checks := healthServer{Server: health.NewServer(), logger: logger}
	closeChecks := func() {}
	if databaseURL != "" {
		pool, err := healthPool(ctx, databaseURL)
		if err != nil {
			return nil, nil, err
		}
		checks.database, closeChecks = pool, pool.Close
	}
	healthpb.RegisterHealthServer(srv, checks)
	return checks.Server, closeChecks, nil
}

// background is the work of a mode, running beside the gRPC server.
type background struct {
	// done receives the result of the work, and stays silent when there is none.
	done   chan error
	cancel context.CancelFunc
	runs   bool
}

func startBackground(run func(context.Context) error) background {
	ctx, cancel := context.WithCancel(context.Background())
	work := background{done: make(chan error, 1), cancel: cancel, runs: run != nil}
	if work.runs {
		go func() { work.done <- run(ctx) }()
	}
	return work
}

// stop cancels the work and waits for its result.
func (b background) stop() error {
	b.cancel()
	if !b.runs {
		return nil
	}
	return <-b.done
}

// stopServer lets the calls in flight finish, then cuts those still running.
func stopServer(srv *grpc.Server, logger *slog.Logger, timeout time.Duration) {
	stopped := make(chan struct{})
	go func() {
		srv.GracefulStop()
		close(stopped)
	}()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	select {
	case <-stopped:
	case <-ctx.Done():
		logger.Warn("calls still running when the shutdown timeout expired")
		srv.Stop()
	}
}
