// Package migrations holds the goose migrations of the workflow schema.
package migrations

import "embed"

// FS is given to the workflow migrate command.
//
//go:embed *.sql
var FS embed.FS
