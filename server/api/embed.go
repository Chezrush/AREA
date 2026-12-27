// Package api embeds the OpenAPI contract of the gateway in the binary.
package api

import _ "embed"

// OpenAPI is the content of openapi.yaml, served as it is on GET /openapi.yaml.
//
//go:embed openapi.yaml
var OpenAPI []byte
