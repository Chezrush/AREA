// Package templates holds the official templates of the Store, one file each. The
// name of a file is the slug of its template. How to add one is explained in
// docs/en/server/official-templates.md.
package templates

import "embed"

// FS holds the files.
//
//go:embed *.json
var FS embed.FS
