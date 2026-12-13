// Package migrations holds the goose migrations of the identity schema.
package migrations

import "embed"

// FS is given to the identity migrate command.
//
//go:embed *.sql
var FS embed.FS
