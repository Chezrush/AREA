// Package connector holds the configuration of the connector service.
package connector

import (
	"encoding/base64"
	"errors"
	"fmt"

	"github.com/Chezrush/AREA/server/internal/platform/crypto"
)

// exampleKey is the key of .env.example. It is public, so only development may use it.
const exampleKey = "area-dev-only-token-key-32-bytes"

// Config is the configuration of connector, read from CONNECTOR_* variables.
type Config struct {
	// TokenKey encrypts third-party secrets: 32 bytes in base64. It is secret.
	TokenKey    string `env:"TOKEN_KEY"`
	Environment string `env:"ENVIRONMENT" envDefault:"development"`
}

// Envelope returns the encryption of third-party secrets, or why the key cannot
// be used. The error never quotes the value.
func (c Config) Envelope() (*crypto.Envelope, error) {
	key, err := base64.StdEncoding.DecodeString(c.TokenKey)
	if err != nil || len(key) != crypto.KeySize {
		return nil, fmt.Errorf("CONNECTOR_TOKEN_KEY must be %d bytes in base64 (openssl rand -base64 32)", crypto.KeySize)
	}
	if string(key) == exampleKey && c.Environment != "development" {
		return nil, errors.New("CONNECTOR_TOKEN_KEY is the public key of .env.example: it is refused outside development")
	}
	return crypto.NewEnvelope(key)
}
