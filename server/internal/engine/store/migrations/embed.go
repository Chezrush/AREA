// Package migrations holds the goose migrations of the engine schema.
package migrations

import "embed"

// FS is given to the engine migrate command.
//
//go:embed *.sql
var FS embed.FS
