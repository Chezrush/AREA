// Command gateway is the only HTTP entry point of the web and mobile clients.
//
// It serves the API described by api/openapi.yaml and its documentation (Scalar), and relays requests
// to the internal services over gRPC. It holds no business logic.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	identityv1 "github.com/Chezrush/AREA/server/gen/area/identity/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/gateway/health"
	"github.com/Chezrush/AREA/server/internal/gateway/httpapi"
	"github.com/Chezrush/AREA/server/internal/gateway/ratelimit"
	"github.com/Chezrush/AREA/server/internal/gateway/shareimage"
	"github.com/Chezrush/AREA/server/internal/platform/authtoken"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
	"github.com/Chezrush/AREA/server/internal/platform/config"
	"github.com/Chezrush/AREA/server/internal/platform/errortracking"
	"github.com/Chezrush/AREA/server/internal/platform/grpcx"
	"github.com/Chezrush/AREA/server/internal/platform/logging"
	"github.com/Chezrush/AREA/server/internal/platform/telemetry"
)

const serviceName = "gateway"

// Set at build time (-ldflags "-X main.version=... -X main.commit=...").
var (
	version = "dev"
	commit  = "none"
)

// Config is the configuration of the gateway, read from the GATEWAY_* variables (see .env.example).
type Config struct {
	HTTPAddr         string        `env:"HTTP_ADDR"         envDefault:":8080"`
	IdentityAddr     string        `env:"IDENTITY_ADDR"     envDefault:"identity:50051"`
	IdentityTimeout  time.Duration `env:"IDENTITY_TIMEOUT"  envDefault:"15s"`
	ConnectorAddr    string        `env:"CONNECTOR_ADDR"    envDefault:"connector:50051"`
	ConnectorTimeout time.Duration `env:"CONNECTOR_TIMEOUT" envDefault:"5s"`
	WorkflowAddr     string        `env:"WORKFLOW_ADDR"     envDefault:"workflow:50051"`
	// WorkflowTimeout covers the checks of a graph and the call to engine that workflow makes.
	WorkflowTimeout time.Duration `env:"WORKFLOW_TIMEOUT" envDefault:"20s"`
	EngineAddr      string        `env:"ENGINE_ADDR"       envDefault:"engine-api:50051"`
	// EngineTimeout bounds a request about runs, which also asks workflow.
	EngineTimeout time.Duration `env:"ENGINE_TIMEOUT" envDefault:"5s"`
	// The other modes of engine serve nothing to the gateway but their health.
	EngineSchedulerAddr string `env:"ENGINE_SCHEDULER_ADDR" envDefault:"engine-scheduler:50051"`
	EngineWorkerAddr    string `env:"ENGINE_WORKER_ADDR"    envDefault:"engine-worker:50051"`
	// OAuthTimeout bounds the end of an authorization, which calls the provider.
	OAuthTimeout time.Duration `env:"OAUTH_TIMEOUT" envDefault:"20s"`
	// ServicesPageURL is the web page that the OAuth callback redirects to.
	ServicesPageURL string `env:"SERVICES_PAGE_URL" envDefault:"/services"`
	// PublicHost is the host name of the site, written on the share images.
	PublicHost string `env:"PUBLIC_HOST" envDefault:"localhost:8080"`
	// ShareImageTimeout bounds the search of what a share image shows and the wait before drawing it.
	ShareImageTimeout time.Duration `env:"SHARE_IMAGE_TIMEOUT" envDefault:"2s"`
	// HealthTimeout bounds the whole check behind GET /health, at most health.MaxTimeout.
	HealthTimeout   time.Duration `env:"HEALTH_TIMEOUT"    envDefault:"800ms"`
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT"  envDefault:"10s"`
	LogLevel        slog.Level    `env:"LOG_LEVEL"         envDefault:"info"`
	Environment     string        `env:"ENVIRONMENT"       envDefault:"development"`
	SentryDSN       string        `env:"SENTRY_DSN"`
	// TokenSigningKey signs the internal tokens: Ed25519 seed in base64. It is secret.
	TokenSigningKey string `env:"TOKEN_SIGNING_KEY"`
	// RedisAddr holds the counters of the limits below (ADR 0010).
	RedisAddr    string        `env:"REDIS_ADDR"    envDefault:"redis:6379"`
	RedisTimeout time.Duration `env:"REDIS_TIMEOUT" envDefault:"500ms"`
	// TrustedProxyHops is the number of reverse proxies in front of the gateway
	// that append the address of their peer to X-Forwarded-For.
	TrustedProxyHops     int           `env:"TRUSTED_PROXY_HOPS"     envDefault:"1"`
	LoginAccountLimit    int           `env:"LOGIN_ACCOUNT_LIMIT"    envDefault:"5"`
	LoginIPLimit         int           `env:"LOGIN_IP_LIMIT"         envDefault:"20"`
	LoginWindow          time.Duration `env:"LOGIN_WINDOW"           envDefault:"15m"`
	LoginEmailLimit      int           `env:"LOGIN_EMAIL_LIMIT"      envDefault:"50"`
	LoginEmailWindow     time.Duration `env:"LOGIN_EMAIL_WINDOW"     envDefault:"1h"`
	RegisterAccountLimit int           `env:"REGISTER_ACCOUNT_LIMIT" envDefault:"3"`
	RegisterIPLimit      int           `env:"REGISTER_IP_LIMIT"      envDefault:"3"`
	RegisterWindow       time.Duration `env:"REGISTER_WINDOW"        envDefault:"1h"`
	ConfirmTokenLimit    int           `env:"CONFIRM_TOKEN_LIMIT"    envDefault:"10"`
	ConfirmIPLimit       int           `env:"CONFIRM_IP_LIMIT"       envDefault:"20"`
	ConfirmWindow        time.Duration `env:"CONFIRM_WINDOW"         envDefault:"15m"`
	// Password resets: see httpapi.AuthLimits.PasswordReset and PasswordResetConfirm.
	PasswordResetAccountLimit   int           `env:"PASSWORD_RESET_ACCOUNT_LIMIT"    envDefault:"5"`
	PasswordResetIPLimit        int           `env:"PASSWORD_RESET_IP_LIMIT"         envDefault:"10"`
	PasswordResetWindow         time.Duration `env:"PASSWORD_RESET_WINDOW"           envDefault:"1h"`
	PasswordResetConfirmIPLimit int           `env:"PASSWORD_RESET_CONFIRM_IP_LIMIT" envDefault:"10"`
	PasswordResetConfirmWindow  time.Duration `env:"PASSWORD_RESET_CONFIRM_WINDOW"   envDefault:"15m"`
	// The second step of a sign-in: see httpapi.AuthLimits.SecondStep.
	SecondStepAccountLimit  int           `env:"SECOND_STEP_ACCOUNT_LIMIT"   envDefault:"5"`
	SecondStepIPLimit       int           `env:"SECOND_STEP_IP_LIMIT"        envDefault:"20"`
	SecondStepWindow        time.Duration `env:"SECOND_STEP_WINDOW"          envDefault:"15m"`
	SecondStepEmailLimit    int           `env:"SECOND_STEP_EMAIL_LIMIT"     envDefault:"10"`
	SecondStepEmailWindow   time.Duration `env:"SECOND_STEP_EMAIL_WINDOW"    envDefault:"1h"`
	TOTPConfirmAccountLimit int           `env:"TOTP_CONFIRM_ACCOUNT_LIMIT"  envDefault:"5"`
	TOTPConfirmIPLimit      int           `env:"TOTP_CONFIRM_IP_LIMIT"       envDefault:"20"`
	TOTPConfirmWindow       time.Duration `env:"TOTP_CONFIRM_WINDOW"         envDefault:"15m"`
	RunUserLimit            int           `env:"RUN_USER_LIMIT"              envDefault:"20"`
	RunWindow               time.Duration `env:"RUN_WINDOW"                  envDefault:"1m"`
}

// checkLimits refuses limits that would block every attempt or none.
func (c Config) checkLimits() error {
	var errs []error
	for name, n := range map[string]int{
		"GATEWAY_LOGIN_ACCOUNT_LIMIT": c.LoginAccountLimit, "GATEWAY_LOGIN_IP_LIMIT": c.LoginIPLimit,
		"GATEWAY_LOGIN_EMAIL_LIMIT":      c.LoginEmailLimit,
		"GATEWAY_REGISTER_ACCOUNT_LIMIT": c.RegisterAccountLimit, "GATEWAY_REGISTER_IP_LIMIT": c.RegisterIPLimit,
		"GATEWAY_PASSWORD_RESET_ACCOUNT_LIMIT": c.PasswordResetAccountLimit, "GATEWAY_PASSWORD_RESET_IP_LIMIT": c.PasswordResetIPLimit,
		"GATEWAY_PASSWORD_RESET_CONFIRM_IP_LIMIT": c.PasswordResetConfirmIPLimit,
		"GATEWAY_CONFIRM_TOKEN_LIMIT":             c.ConfirmTokenLimit, "GATEWAY_CONFIRM_IP_LIMIT": c.ConfirmIPLimit,
		"GATEWAY_SECOND_STEP_ACCOUNT_LIMIT": c.SecondStepAccountLimit, "GATEWAY_SECOND_STEP_IP_LIMIT": c.SecondStepIPLimit,
		"GATEWAY_SECOND_STEP_EMAIL_LIMIT":    c.SecondStepEmailLimit,
		"GATEWAY_TOTP_CONFIRM_ACCOUNT_LIMIT": c.TOTPConfirmAccountLimit, "GATEWAY_TOTP_CONFIRM_IP_LIMIT": c.TOTPConfirmIPLimit,
		"GATEWAY_RUN_USER_LIMIT": c.RunUserLimit,
	} {
		if n < 1 {
			errs = append(errs, fmt.Errorf("%s must be at least 1", name))
		}
	}
	for name, d := range map[string]time.Duration{
		"GATEWAY_LOGIN_WINDOW": c.LoginWindow, "GATEWAY_LOGIN_EMAIL_WINDOW": c.LoginEmailWindow,
		"GATEWAY_REGISTER_WINDOW":       c.RegisterWindow,
		"GATEWAY_CONFIRM_WINDOW":        c.ConfirmWindow,
		"GATEWAY_PASSWORD_RESET_WINDOW": c.PasswordResetWindow, "GATEWAY_PASSWORD_RESET_CONFIRM_WINDOW": c.PasswordResetConfirmWindow,
		"GATEWAY_SECOND_STEP_WINDOW": c.SecondStepWindow, "GATEWAY_SECOND_STEP_EMAIL_WINDOW": c.SecondStepEmailWindow,
		"GATEWAY_TOTP_CONFIRM_WINDOW": c.TOTPConfirmWindow,
		"GATEWAY_RUN_WINDOW":          c.RunWindow,
	} {
		if d < time.Second {
			errs = append(errs, fmt.Errorf("%s must be at least 1s", name))
		}
	}
	if c.RedisTimeout <= 0 {
		errs = append(errs, errors.New("GATEWAY_REDIS_TIMEOUT must be positive"))
	}
	if c.TrustedProxyHops < 0 {
		errs = append(errs, errors.New("GATEWAY_TRUSTED_PROXY_HOPS must not be negative"))
	}
	return errors.Join(errs...)
}

// validate refuses a configuration the gateway cannot work with.
func (c Config) validate() error {
	if c.HealthTimeout <= 0 {
		return fmt.Errorf("GATEWAY_HEALTH_TIMEOUT must be above zero, got %s", c.HealthTimeout)
	}
	return nil
}

func main() {
	healthcheck := flag.Bool("healthcheck", false, "check that the gateway answers, then exit (Docker healthcheck)")
	flag.Parse()

	cfg, err := config.Load[Config]("GATEWAY_")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if *healthcheck {
		if err := probe(cfg.HTTPAddr); err != nil {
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

// hidesDocs tells whether /docs and /openapi.yaml answer 404. They are for developers, who have staging
// and their own machine.
func (c Config) hidesDocs() bool { return c.Environment == "production" }

func run(cfg Config) error {
	if err := cfg.validate(); err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := cfg.checkLimits(); err != nil {
		return err
	}

	shutdownTelemetry, err := telemetry.Setup(context.Background(), serviceName, version)
	if err != nil {
		return err
	}
	logger := logging.New(os.Stdout, serviceName, cfg.LogLevel, telemetry.Enabled())
	flushErrors, err := errortracking.Init(cfg.SentryDSN, cfg.Environment, serviceName+"@"+version)
	if err != nil {
		return err
	}
	defer flushErrors()

	issuer, err := authtoken.NewIssuer(cfg.TokenSigningKey, cfg.Environment, clock.System{})
	if err != nil {
		return fmt.Errorf("GATEWAY_TOKEN_SIGNING_KEY: %w", err)
	}
	// Every connection to a service carries this: it signs the user of the
	// request into the call.
	signed := grpc.WithChainUnaryInterceptor(issuer.UnaryClientInterceptor())

	identityConn, err := grpcx.NewClient(cfg.IdentityAddr, signed)
	if err != nil {
		return err
	}
	defer func() { _ = identityConn.Close() }()

	connectorConn, err := grpcx.NewClient(cfg.ConnectorAddr, signed)
	if err != nil {
		return err
	}
	defer func() { _ = connectorConn.Close() }()

	workflowConn, err := grpcx.NewClient(cfg.WorkflowAddr, signed)
	if err != nil {
		return err
	}
	defer func() { _ = workflowConn.Close() }()

	engineConn, err := grpcx.NewClient(cfg.EngineAddr, signed)
	if err != nil {
		return err
	}
	defer func() { _ = engineConn.Close() }()

	schedulerConn, err := grpcx.NewClient(cfg.EngineSchedulerAddr)
	if err != nil {
		return err
	}
	defer func() { _ = schedulerConn.Close() }()

	workerConn, err := grpcx.NewClient(cfg.EngineWorkerAddr)
	if err != nil {
		return err
	}
	defer func() { _ = workerConn.Close() }()

	if cfg.HealthTimeout > health.MaxTimeout {
		logger.Warn("GATEWAY_HEALTH_TIMEOUT lowered", slog.Duration("asked", cfg.HealthTimeout), slog.Duration("used", health.MaxTimeout))
	}
	checker := health.NewChecker(cfg.HealthTimeout,
		health.Dependency{Name: "identity", Client: healthpb.NewHealthClient(identityConn), Database: true},
		health.Dependency{Name: "connector", Client: healthpb.NewHealthClient(connectorConn), Database: true},
		health.Dependency{Name: "workflow", Client: healthpb.NewHealthClient(workflowConn), Database: true},
		health.Dependency{Name: "engine", Client: healthpb.NewHealthClient(engineConn), Database: true},
		health.Dependency{Name: "engine-scheduler", Client: healthpb.NewHealthClient(schedulerConn), Database: true},
		health.Dependency{Name: "engine-worker", Client: healthpb.NewHealthClient(workerConn), Database: true},
	)
	limiter := ratelimit.NewRedis(cfg.RedisAddr, cfg.RedisTimeout)
	defer func() { _ = limiter.Close() }()

	pictures, err := shareimage.New(cfg.PublicHost)
	if err != nil {
		return err
	}

	api := httpapi.NewServer(checker,
		identityv1.NewIdentityServiceClient(identityConn), cfg.IdentityTimeout,
		connectorv1.NewConnectorServiceClient(connectorConn), cfg.ConnectorTimeout,
		workflowv1.NewWorkflowServiceClient(workflowConn), cfg.WorkflowTimeout,
		enginev1.NewEngineServiceClient(engineConn), cfg.EngineTimeout,
		httpapi.OAuthSettings{ServicesPage: cfg.ServicesPageURL, Timeout: cfg.OAuthTimeout, Logger: logger},
		httpapi.AuthLimits{
			Limiter: limiter,
			Login: httpapi.AttemptLimit{
				PerAccount: cfg.LoginAccountLimit, PerIP: cfg.LoginIPLimit, Window: cfg.LoginWindow,
				PerEmail: cfg.LoginEmailLimit, EmailWindow: cfg.LoginEmailWindow,
			},
			Register: httpapi.AttemptLimit{PerAccount: cfg.RegisterAccountLimit, PerIP: cfg.RegisterIPLimit, Window: cfg.RegisterWindow},
			Confirm:  httpapi.AttemptLimit{PerAccount: cfg.ConfirmTokenLimit, PerIP: cfg.ConfirmIPLimit, Window: cfg.ConfirmWindow},
			PasswordReset: httpapi.AttemptLimit{
				PerAccount: cfg.PasswordResetAccountLimit, PerIP: cfg.PasswordResetIPLimit, Window: cfg.PasswordResetWindow,
			},
			PasswordResetConfirm: httpapi.AttemptLimit{PerIP: cfg.PasswordResetConfirmIPLimit, Window: cfg.PasswordResetConfirmWindow},
			SecondStep: httpapi.AttemptLimit{
				PerAccount: cfg.SecondStepAccountLimit, PerIP: cfg.SecondStepIPLimit, Window: cfg.SecondStepWindow,
				PerEmail: cfg.SecondStepEmailLimit, EmailWindow: cfg.SecondStepEmailWindow,
			},
			TOTPConfirm:      httpapi.AttemptLimit{PerAccount: cfg.TOTPConfirmAccountLimit, PerIP: cfg.TOTPConfirmIPLimit, Window: cfg.TOTPConfirmWindow},
			Runs:             httpapi.UserLimit{PerUser: cfg.RunUserLimit, Window: cfg.RunWindow},
			TrustedProxyHops: cfg.TrustedProxyHops,
			Logger:           logger,
		}).
		WithFiles(workflowv1.NewWorkflowFileServiceClient(workflowConn)).
		WithTemplates(workflowv1.NewTemplateServiceClient(workflowConn)).
		WithShareImages(pictures, cfg.ShareImageTimeout, logger)
	api.HideDocs = cfg.hidesDocs()
	handler, err := httpapi.NewHandler(api, logger)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelWarn),
	}

	serveErr := make(chan error, 1)
	go func() {
		logger.Info("gateway started", slog.String("addr", cfg.HTTPAddr), slog.String("version", version), slog.String("commit", commit))
		serveErr <- srv.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		return fmt.Errorf("HTTP server: %w", err)
	case <-ctx.Done():
	}

	logger.Info("gateway stopping")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	err = srv.Shutdown(shutdownCtx)
	if errors.Is(err, context.DeadlineExceeded) {
		logger.Warn("requests still running when the shutdown timeout expired")
		err = srv.Close()
	}
	// An unreachable collector must not turn a requested stop into a failure.
	if flushErr := shutdownTelemetry(); flushErr != nil {
		logger.Warn("telemetry flush failed", slog.Any("error", flushErr))
	}
	return err
}

// probe checks that the gateway answers over HTTP. A 503 (an internal service is unavailable) counts
// as an answer: the gateway container is alive and must not be restarted for that.
func probe(addr string) error {
	// Not platform/egress: the probe calls the gateway itself on loopback,
	// which egress refuses (contract § 6).
	client := &http.Client{Timeout: 3 * time.Second}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://"+grpcx.LocalAddr(addr)+"/health", http.NoBody)
	if err != nil {
		return fmt.Errorf("probe: %w", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("healthcheck: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusServiceUnavailable {
		return fmt.Errorf("healthcheck: status %d", resp.StatusCode)
	}
	return nil
}
