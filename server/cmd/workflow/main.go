// Command workflow is the gRPC service that stores and validates workflows.
package main

import (
	"context"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/config"
	"github.com/Chezrush/AREA/server/internal/platform/grpcx"
	"github.com/Chezrush/AREA/server/internal/platform/service"
	"github.com/Chezrush/AREA/server/internal/workflow"
	"github.com/Chezrush/AREA/server/internal/workflow/grpcapi"
	"github.com/Chezrush/AREA/server/internal/workflow/store/migrations"
	"github.com/Chezrush/AREA/server/internal/workflow/validation"
)

// Set at build time (-ldflags "-X main.version=... -X main.commit=...").
var (
	version = "dev"
	commit  = "none"
)

func main() {
	service.Main(service.Spec{
		Name:       "workflow",
		EnvPrefix:  "WORKFLOW_",
		Version:    version,
		Commit:     commit,
		Migrations: migrations.FS,
		Setup:      setup,
	})
}

func setup(_ context.Context, rt service.Runtime) (service.Process, error) {
	cfg, err := config.Load[workflow.Config](rt.EnvPrefix)
	if err != nil {
		return service.Process{}, err
	}
	if err := cfg.Validate(); err != nil {
		return service.Process{}, err
	}
	// GetCatalog is anonymous at connector: no token goes with it.
	connector, err := grpcx.NewClient(cfg.ConnectorAddr)
	if err != nil {
		return service.Process{}, err
	}
	validator := validation.New(connectorv1.NewConnectorServiceClient(connector), cfg.ConnectorTimeout)
	workflowv1.RegisterWorkflowServiceServer(rt.GRPC, grpcapi.New(validator, rt.Logger))
	return service.Process{Close: func() { _ = connector.Close() }}, nil
}
