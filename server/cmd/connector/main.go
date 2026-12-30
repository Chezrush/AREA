// Command connector is the only service that talks to third parties and reads their tokens.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	"github.com/Chezrush/AREA/server/internal/connector"
	"github.com/Chezrush/AREA/server/internal/connector/app"
	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/connector/grpcapi"
	"github.com/Chezrush/AREA/server/internal/connector/providers"
	"github.com/Chezrush/AREA/server/internal/connector/providers/ai"
	"github.com/Chezrush/AREA/server/internal/connector/store"
	"github.com/Chezrush/AREA/server/internal/connector/store/migrations"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
	"github.com/Chezrush/AREA/server/internal/platform/config"
	"github.com/Chezrush/AREA/server/internal/platform/egress"
	"github.com/Chezrush/AREA/server/internal/platform/service"
)

// Set at build time (-ldflags "-X main.version=... -X main.commit=...").
var (
	version = "dev"
	commit  = "none"
)

func main() {
	service.Main(service.Spec{
		Name:       "connector",
		EnvPrefix:  "CONNECTOR_",
		Version:    version,
		Commit:     commit,
		Migrations: migrations.FS,
		Setup:      setup,
		// The catalogue is the same for everyone. The others run in the
		// background, where no request of a user gave a token (see the contract
		// of ConnectorService).
		AnonymousMethods: []string{
			connectorv1.ConnectorService_GetCatalog_FullMethodName,
			connectorv1.ConnectorService_Poll_FullMethodName,
			connectorv1.ConnectorService_Execute_FullMethodName,
			connectorv1.ConnectorService_IngestWebhook_FullMethodName,
			connectorv1.ConnectorService_Subscribe_FullMethodName,
			connectorv1.ConnectorService_Unsubscribe_FullMethodName,
			connectorv1.ConnectorService_CheckConnections_FullMethodName,
		},
	})
}

func setup(ctx context.Context, rt service.Runtime) (service.Process, error) {
	cfg, err := config.Load[connector.Config](rt.EnvPrefix)
	if err != nil {
		return service.Process{}, err
	}
	if err := cfg.Validate(); err != nil {
		return service.Process{}, err
	}
	// A wrong key stops the service now, not at the first connection.
	envelope, err := cfg.Envelope()
	if err != nil {
		return service.Process{}, err
	}
	// An unusable prompt file stops the service now, not at the first run.
	assistant, err := ai.Load(cfg.AIPromptsDir, cfg.AIModelImpl)
	if err != nil {
		return service.Process{}, err
	}
	modules := append(providers.All(), assistant)
	// An invalid manifest stops the service now, not at the first request.
	built, err := catalog.Build(modules)
	if err != nil {
		return service.Process{}, err
	}
	rt.Logger.InfoContext(ctx, "catalogue loaded", slog.Int("providers", len(built.GetProviders())), slog.String("catalog_version", built.GetCatalogVersion()))
	declared, err := catalog.OAuthProviders(modules)
	if err != nil {
		return service.Process{}, err
	}
	// A component without handler stops the service now, not at its first run.
	handlers, err := catalog.Registry(modules)
	if err != nil {
		return service.Process{}, err
	}
	client, err := egress.New(egress.Config{Timeout: cfg.ProviderTimeout, MaxResponseBytes: cfg.ProviderMaxResponseBytes})
	if err != nil {
		return service.Process{}, err
	}
	if rt.DatabaseURL == "" {
		return service.Process{}, errors.New("connector: DATABASE_URL is required")
	}
	pool, err := store.OpenPool(ctx, rt.DatabaseURL, len(declared)*app.RefreshesPerProvider)
	if err != nil {
		return service.Process{}, fmt.Errorf("connector: %w", err)
	}
	data := store.New(pool, cfg.ProviderTimeout)
	connections := app.New(data, envelope, client, clock.System{}, declared, os.Getenv, app.Settings{
		RedirectURL:     cfg.OAuthRedirectURL,
		StateTTL:        cfg.OAuthStateTTL,
		RefreshMargin:   cfg.TokenRefreshMargin,
		ReturnURLs:      cfg.MobileReturnURLs,
		ProviderTimeout: cfg.ProviderTimeout,
		RevokeTimeout:   cfg.RevokeTimeout,
	}, rt.Logger)
	runner := app.NewRunner(connections, data, handlers, app.RunSettings{
		BatchEvents: cfg.PollBatchEvents,
		BatchBytes:  cfg.PollBatchBytes,
		Lease:       cfg.ExecutionLease,
		Retention:   cfg.ExecutionRetention,

		OptionsTimeout:  cfg.OptionsTimeout,
		OptionsTTL:      cfg.OptionsCacheTTL,
		OptionsCapacity: cfg.OptionsCacheSize,
	})
	connectorv1.RegisterConnectorServiceServer(rt.GRPC, grpcapi.New(built, connections, runner, rt.Logger))
	return service.Process{Close: pool.Close}, nil
}
