// Command connector is the only service that talks to third parties and reads their tokens.
package main

import (
	"context"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	"github.com/Chezrush/AREA/server/internal/connector"
	"github.com/Chezrush/AREA/server/internal/connector/store/migrations"
	"github.com/Chezrush/AREA/server/internal/platform/config"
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
		},
	})
}

func setup(_ context.Context, rt service.Runtime) (service.Process, error) {
	cfg, err := config.Load[connector.Config](rt.EnvPrefix)
	if err != nil {
		return service.Process{}, err
	}
	// Nothing encrypts yet: a wrong key stops the service now, not at the first connection.
	if _, err := cfg.Envelope(); err != nil {
		return service.Process{}, err
	}
	return service.Process{}, nil
}
