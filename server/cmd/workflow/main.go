// Command workflow is the gRPC service that stores and validates workflows.
package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
	"github.com/Chezrush/AREA/server/internal/platform/config"
	"github.com/Chezrush/AREA/server/internal/platform/grpcx"
	"github.com/Chezrush/AREA/server/internal/platform/service"
	"github.com/Chezrush/AREA/server/internal/workflow"
	"github.com/Chezrush/AREA/server/internal/workflow/app"
	"github.com/Chezrush/AREA/server/internal/workflow/app/portable"
	"github.com/Chezrush/AREA/server/internal/workflow/grpcapi"
	"github.com/Chezrush/AREA/server/internal/workflow/services"
	"github.com/Chezrush/AREA/server/internal/workflow/store"
	"github.com/Chezrush/AREA/server/internal/workflow/store/migrations"
	"github.com/Chezrush/AREA/server/internal/workflow/validation"
	"github.com/Chezrush/AREA/server/templates"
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
		// engine reads versions outside any request of a user (see the contract
		// of WorkflowService).
		AnonymousMethods: []string{workflowv1.WorkflowService_GetVersion_FullMethodName},
	})
}

func setup(ctx context.Context, rt service.Runtime) (service.Process, error) {
	cfg, err := config.Load[workflow.Config](rt.EnvPrefix)
	if err != nil {
		return service.Process{}, err
	}
	if err := cfg.Validate(); err != nil {
		return service.Process{}, err
	}
	if rt.DatabaseURL == "" {
		return service.Process{}, errors.New("workflow: DATABASE_URL is required")
	}
	pool, err := pgxpool.New(ctx, rt.DatabaseURL)
	if err != nil {
		return service.Process{}, fmt.Errorf("workflow: %w", err)
	}
	// GetCatalog, CheckConnections and SetHook are anonymous where they are served: no token goes
	// with them. ListConnections gets the token of the user whose call is served.
	connector, err := grpcx.NewClient(cfg.ConnectorAddr)
	if err != nil {
		pool.Close()
		return service.Process{}, err
	}
	engine, err := grpcx.NewClient(cfg.EngineAddr)
	if err != nil {
		_ = connector.Close()
		pool.Close()
		return service.Process{}, err
	}
	connectorClient := connectorv1.NewConnectorServiceClient(connector)
	validator := validation.New(connectorClient, cfg.ConnectorTimeout)
	stored := store.New(pool)
	workflows := app.New(stored, validator, enginev1.NewEngineServiceClient(engine), connectorClient, clock.System{},
		app.Timeouts{Connector: cfg.ConnectorTimeout, Engine: cfg.EngineTimeout})
	workflows.LimitPerUser(cfg.MaxPerUser)
	server := grpcapi.New(workflows, validator, rt.Logger)
	workflowv1.RegisterWorkflowServiceServer(rt.GRPC, server)
	files := portable.New(workflows, services.New(connectorClient, cfg.ConnectorTimeout))
	workflowv1.RegisterWorkflowFileServiceServer(rt.GRPC, grpcapi.NewFileServer(files, server))
	official, err := portable.NewTemplates(templates.FS, files, stored)
	if err != nil {
		_ = connector.Close()
		_ = engine.Close()
		pool.Close()
		return service.Process{}, fmt.Errorf("workflow: %w", err)
	}
	workflowv1.RegisterTemplateServiceServer(rt.GRPC, grpcapi.NewTemplateServer(official, server))
	return service.Process{Close: func() {
		_ = connector.Close()
		_ = engine.Close()
		pool.Close()
	}}, nil
}
