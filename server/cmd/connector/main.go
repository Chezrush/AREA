// Command connector is the only service that talks to third parties and reads their tokens.
package main

import "github.com/Chezrush/AREA/server/internal/platform/service"

// Set at build time (-ldflags "-X main.version=... -X main.commit=...").
var (
	version = "dev"
	commit  = "none"
)

func main() {
	service.Main(service.Spec{
		Name:      "connector",
		EnvPrefix: "CONNECTOR_",
		Version:   version,
		Commit:    commit,
	})
}
