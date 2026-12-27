// Package httpapi implements the public HTTP API of the gateway, described by api/openapi.yaml.
package httpapi

//go:generate go tool oapi-codegen -config ../../../api/oapi-codegen.yaml ../../../api/openapi.yaml
