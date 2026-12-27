// Package config loads the configuration of a service from its environment variables.
//
// Each service describes its configuration in a tagged struct (`env:"..."`, `envDefault:"..."`,
// `required:"true"`) and all its variables carry its prefix (GATEWAY_, IDENTITY_...). Loading fails
// at start-up when a variable is missing or invalid: a badly configured service does not half start.
package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
)

// Load fills a T from the environment variables that start with prefix.
func Load[T any](prefix string) (T, error) {
	cfg, err := env.ParseAsWithOptions[T](env.Options{Prefix: prefix})
	if err != nil {
		return cfg, fmt.Errorf("configuration %s*: %w", prefix, err)
	}
	return cfg, nil
}
