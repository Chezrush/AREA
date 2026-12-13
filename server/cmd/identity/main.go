// Command identity is the gRPC service of accounts, authentication and sessions.
package main

import (
	"github.com/Chezrush/AREA/server/internal/identity/store/migrations"
	"github.com/Chezrush/AREA/server/internal/platform/service"
)

// Set at build time (-ldflags "-X main.version=... -X main.commit=...").
var (
	version = "dev"
	commit  = "none"
)

func main() {
	service.Main(service.Spec{
		Name:       "identity",
		EnvPrefix:  "IDENTITY_",
		Version:    version,
		Commit:     commit,
		Migrations: migrations.FS,
	})
}
