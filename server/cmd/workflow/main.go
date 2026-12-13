// Command workflow is the gRPC service that stores and validates workflows.
package main

import (
	"github.com/Chezrush/AREA/server/internal/platform/service"
	"github.com/Chezrush/AREA/server/internal/workflow/store/migrations"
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
	})
}
