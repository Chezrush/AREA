// Package config charge la configuration d'un service depuis ses variables d'environnement.
//
// Chaque service décrit sa configuration dans une struct annotée (`env:"..."`, `envDefault:"..."`,
// `required:"true"`) et toutes ses variables portent son préfixe (GATEWAY_, IDENTITY_...). Le
// chargement échoue au démarrage si une variable est absente ou invalide : un service mal configuré
// ne démarre pas à moitié.
package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
)

// Load remplit cfg à partir des variables d'environnement préfixées par prefix.
func Load[T any](prefix string) (T, error) {
	cfg, err := env.ParseAsWithOptions[T](env.Options{Prefix: prefix})
	if err != nil {
		return cfg, fmt.Errorf("configuration %s*: %w", prefix, err)
	}
	return cfg, nil
}
