// Command engine drives every run. One binary, three modes: api, scheduler, worker.
package main

import (
	"github.com/Chezrush/AREA/server/internal/engine/app"
	"github.com/Chezrush/AREA/server/internal/engine/store/migrations"
	"github.com/Chezrush/AREA/server/internal/platform/service"
)

// Set at build time (-ldflags "-X main.version=... -X main.commit=...").
var (
	version = "dev"
	commit  = "none"
)

func main() {
	service.Main(service.Spec{
		Name:       "engine",
		EnvPrefix:  "ENGINE_",
		Modes:      []string{"api", "scheduler", "worker"},
		Version:    version,
		Commit:     commit,
		Setup:      app.Setup,
		Migrations: migrations.FS,
	})
}
