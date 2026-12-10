// Package httpapi implémente l'API HTTP publique de la gateway, décrite par api/openapi.yaml.
package httpapi

//go:generate go tool oapi-codegen -config ../../../api/oapi-codegen.yaml ../../../api/openapi.yaml
