// Package api embarque le contrat OpenAPI de la gateway dans le binaire.
package api

import _ "embed"

// OpenAPI est le contenu de openapi.yaml, servi tel quel sur GET /openapi.yaml.
//
//go:embed openapi.yaml
var OpenAPI []byte
