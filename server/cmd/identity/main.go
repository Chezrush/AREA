// Command identity is the gRPC service of accounts, authentication and sessions.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Chezrush/AREA/authkit/events"
	"github.com/Chezrush/AREA/authkit/session"
	"github.com/Chezrush/AREA/authkit/storage/postgres"

	identityv1 "github.com/Chezrush/AREA/server/gen/area/identity/v1"
	"github.com/Chezrush/AREA/server/internal/identity"
	"github.com/Chezrush/AREA/server/internal/identity/app"
	"github.com/Chezrush/AREA/server/internal/identity/eventjobs"
	"github.com/Chezrush/AREA/server/internal/identity/grpcapi"
	"github.com/Chezrush/AREA/server/internal/identity/mail"
	"github.com/Chezrush/AREA/server/internal/identity/store/migrations"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
	"github.com/Chezrush/AREA/server/internal/platform/config"
	"github.com/Chezrush/AREA/server/internal/platform/queue"
	"github.com/Chezrush/AREA/server/internal/platform/queue/riverq"
	"github.com/Chezrush/AREA/server/internal/platform/service"
)

// Set at build time (-ldflags "-X main.version=... -X main.commit=...").
var (
	version = "dev"
	commit  = "none"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == staffCommand {
		if err := runStaff(context.Background(), os.Args[2:], os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	service.Main(service.Spec{
		Name:       "identity",
		EnvPrefix:  "IDENTITY_",
		Version:    version,
		Commit:     commit,
		Migrations: migrations.FS(),
		Setup:      setup,
		// gateway calls these before it knows the user: a session is named by
		// its token.
		AnonymousMethods: []string{
			identityv1.IdentityService_Register_FullMethodName,
			identityv1.IdentityService_ConfirmEmail_FullMethodName,
			identityv1.IdentityService_RequestPasswordReset_FullMethodName,
			identityv1.IdentityService_ResetPassword_FullMethodName,
			identityv1.IdentityService_Login_FullMethodName,
			identityv1.IdentityService_CompleteSecondStep_FullMethodName,
			identityv1.IdentityService_BeginPasskeySecondStep_FullMethodName,
			identityv1.IdentityService_ValidateSession_FullMethodName,
			identityv1.IdentityService_Logout_FullMethodName,
		},
	})
}

func setup(ctx context.Context, rt service.Runtime) (service.Process, error) {
	cfg, err := config.Load[identity.Config](rt.EnvPrefix)
	if err != nil {
		return service.Process{}, err
	}
	if err := cfg.Validate(); err != nil {
		return service.Process{}, err
	}
	if rt.DatabaseURL == "" {
		return service.Process{}, errors.New("identity: DATABASE_URL is required")
	}
	// A missing or wrong key must stop the start-up, not the first enrolment.
	totpEnvelope, err := cfg.TOTPEnvelope()
	if err != nil {
		return service.Process{}, err
	}
	rt.Logger.InfoContext(ctx, "totp encryption key", slog.String("key_id", totpEnvelope.KeyID()))
	library, err := cfg.NewLibrary()
	if err != nil {
		return service.Process{}, err
	}
	rt.Logger.InfoContext(ctx, "external sign-in providers", slog.Any("providers", library.Federation.IDs()))
	sender, err := mail.New(mail.Config{
		Addr:            cfg.SMTPAddr,
		Username:        cfg.SMTPUsername,
		Password:        cfg.SMTPPassword,
		From:            cfg.SMTPFrom,
		ConfirmationURL: cfg.ConfirmationURL,
		ConfirmationTTL: cfg.ConfirmationTTL,
		ResetURL:        cfg.PasswordResetURL,
		ResetTTL:        cfg.PasswordResetTTL,
		Clock:           clock.System{},
	})
	if err != nil {
		return service.Process{}, err
	}
	pool, err := pgxpool.New(ctx, rt.DatabaseURL)
	if err != nil {
		return service.Process{}, fmt.Errorf("identity: %w", err)
	}
	store := postgres.New(pool)
	jobs, err := eventQueue(pool, cfg, events.NewHandler(store, sender, clock.System{}, cfg.SMTPTimeout), rt.Logger)
	if err != nil {
		pool.Close()
		return service.Process{}, err
	}
	outbox := postgres.NewOutbox(eventjobs.NewQueue(jobs))
	accounts, err := app.New(store.WithOutbox(outbox), totpEnvelope, sender, clock.System{}, app.Settings{
		Sessions: session.Settings{
			User:       session.Lifetimes{Idle: cfg.SessionIdleTTL, Max: cfg.SessionMaxTTL},
			BackOffice: session.Lifetimes{Idle: cfg.BackOfficeSessionIdleTTL, Max: cfg.BackOfficeSessionMaxTTL},
		},
		ConfirmationTTL: cfg.ConfirmationTTL,
		ResetTTL:        cfg.PasswordResetTTL,
		SendTimeout:     cfg.SMTPTimeout,
		HashConcurrency: cfg.HashConcurrency,
		ReauthWindow:    cfg.ReauthWindow,
		RelyingParty:    cfg.RelyingParty(),
	}, rt.Logger)
	if err != nil {
		pool.Close()
		return service.Process{}, err
	}
	identityv1.RegisterIdentityServiceServer(rt.GRPC, grpcapi.New(accounts, rt.Logger))
	return service.Process{
		Run: func(ctx context.Context) error { return jobs.Run(ctx, rt.ShutdownTimeout) },
		// The calls are over by now: the reset e-mails that they started still need the database.
		// Each is bounded by 3 SMTP_TIMEOUT, which stop_grace_period in compose.yaml counts.
		Close: func() {
			accounts.Wait()
			pool.Close()
		},
	}, nil
}

const (
	// jobMargin is the time an event job has for its database work, on top of its e-mail: it covers
	// the read of the event and the bounded record of the sending.
	jobMargin = 15 * time.Second
	// rescueMargin lets a job cancelled at its timeout record its result before it counts as lost.
	rescueMargin = time.Minute
)

// eventQueue returns the queue that handles the identity events.
func eventQueue(pool *pgxpool.Pool, cfg identity.Config, handler eventjobs.Handler, logger *slog.Logger) (*riverq.Queue, error) {
	workers := riverq.NewWorkers()
	riverq.AddWorker(workers, eventjobs.NewWorker(handler, logger))
	timeout := cfg.SMTPTimeout + jobMargin
	return riverq.New(pool, queue.Config{
		Concurrency:        cfg.EventConcurrency,
		DefaultMaxAttempts: cfg.EventMaxAttempts,
		JobTimeout:         timeout,
		RescueAfter:        timeout + rescueMargin,
	}, workers)
}
