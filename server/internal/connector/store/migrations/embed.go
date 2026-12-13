// Package migrations holds the goose migrations of the connector schema.
package migrations

import "embed"

// FS is given to the connector migrate command.
//
//go:embed *.sql
var FS embed.FS
