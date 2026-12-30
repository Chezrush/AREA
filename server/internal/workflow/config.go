// Package workflow holds the configuration of the workflow service.
package workflow

import (
	"errors"
	"time"
)

// Config is the configuration of workflow, read from WORKFLOW_* variables.
type Config struct {
	// ConnectorAddr is where the catalogue and the connections are read.
	ConnectorAddr    string        `env:"CONNECTOR_ADDR"    envDefault:"connector:50051"`
	ConnectorTimeout time.Duration `env:"CONNECTOR_TIMEOUT" envDefault:"5s"`
	// EngineAddr is where the hooks are sent.
	EngineAddr    string        `env:"ENGINE_ADDR"    envDefault:"engine-api:50051"`
	EngineTimeout time.Duration `env:"ENGINE_TIMEOUT" envDefault:"5s"`
	// MaxPerUser is how many workflows one user may have.
	MaxPerUser int `env:"MAX_PER_USER" envDefault:"100"`
}

// Validate refuses a configuration that no call to another service can work with.
func (c Config) Validate() error {
	var errs []error
	if c.ConnectorAddr == "" {
		errs = append(errs, errors.New("WORKFLOW_CONNECTOR_ADDR must be set"))
	}
	if c.ConnectorTimeout <= 0 {
		errs = append(errs, errors.New("WORKFLOW_CONNECTOR_TIMEOUT must be positive"))
	}
	if c.EngineAddr == "" {
		errs = append(errs, errors.New("WORKFLOW_ENGINE_ADDR must be set"))
	}
	if c.EngineTimeout <= 0 {
		errs = append(errs, errors.New("WORKFLOW_ENGINE_TIMEOUT must be positive"))
	}
	if c.MaxPerUser <= 0 {
		errs = append(errs, errors.New("WORKFLOW_MAX_PER_USER must be positive"))
	}
	return errors.Join(errs...)
}
