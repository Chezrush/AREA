// Command identity is the gRPC service of accounts, authentication and sessions.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Chezrush/AREA/authkit/session"
	"github.com/Chezrush/AREA/authkit/storage/postgres"
	"github.com/Chezrush/AREA/authkit/storage/postgres/migrations"

	identityv1 "github.com/Chezrush/AREA/server/gen/area/identity/v1"
	"github.com/Chezrush/AREA/server/internal/identity"
	"github.com/Chezrush/AREA/server/internal/identity/app"
	"github.com/Chezrush/AREA/server/internal/identity/grpcapi"
	"github.com/Chezrush/AREA/server/internal/identity/mail"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
	"github.com/Chezrush/AREA/server/internal/platform/config"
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
		Migrations: migrations.FS,
		Setup:      setup,
		// gateway calls these before it knows the user: a session is named by
		// its token.
		AnonymousMethods: []string{
			identityv1.IdentityService_Register_FullMethodName,
			identityv1.IdentityService_ConfirmEmail_FullMethodName,
			identityv1.IdentityService_Login_FullMethodName,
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
		Clock:           clock.System{},
	})
	if err != nil {
		return service.Process{}, err
	}
	pool, err := pgxpool.New(ctx, rt.DatabaseURL)
	if err != nil {
		return service.Process{}, fmt.Errorf("identity: %w", err)
	}
	accounts := app.New(postgres.New(pool), sender, clock.System{}, app.Settings{
		Sessions: session.Settings{
			User:       session.Lifetimes{Idle: cfg.SessionIdleTTL, Max: cfg.SessionMaxTTL},
			BackOffice: session.Lifetimes{Idle: cfg.BackOfficeSessionIdleTTL, Max: cfg.BackOfficeSessionMaxTTL},
		},
		ConfirmationTTL: cfg.ConfirmationTTL,
		SendTimeout:     cfg.SMTPTimeout,
		HashConcurrency: cfg.HashConcurrency,
	}, rt.Logger)
	identityv1.RegisterIdentityServiceServer(rt.GRPC, grpcapi.New(accounts, rt.Logger))
	return service.Process{Close: pool.Close}, nil
}
