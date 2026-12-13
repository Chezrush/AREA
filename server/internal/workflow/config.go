// Package workflow holds the configuration of the workflow service.
package workflow

import (
	"errors"
	"time"
)

// Config is the configuration of workflow, read from WORKFLOW_* variables.
type Config struct {
	// ConnectorAddr is where the catalogue is read.
	ConnectorAddr    string        `env:"CONNECTOR_ADDR"    envDefault:"connector:50051"`
	ConnectorTimeout time.Duration `env:"CONNECTOR_TIMEOUT" envDefault:"5s"`
}

// Validate refuses a configuration that no call to connector can work with.
func (c Config) Validate() error {
	var errs []error
	if c.ConnectorAddr == "" {
		errs = append(errs, errors.New("WORKFLOW_CONNECTOR_ADDR must be set"))
	}
	if c.ConnectorTimeout <= 0 {
		errs = append(errs, errors.New("WORKFLOW_CONNECTOR_TIMEOUT must be positive"))
	}
	return errors.Join(errs...)
}
