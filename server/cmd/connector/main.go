// Command connector is the only service that talks to third parties and reads their tokens.
package main

import (
	"context"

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
