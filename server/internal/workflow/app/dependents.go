package app

import (
	"context"
	"uuid"

	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

const (
	// MaxDependents bounds the workflows listed for one provider.
	MaxDependents = 50
	// maxProviders is a page of connections, one per provider.
	maxProviders = 100
)

// Dependent is a workflow that uses a provider.
type Dependent struct {
	ID      uuid.UUID
	Name    string
	Enabled bool
}

// Dependents is the workflows of a user that use one provider.
type Dependents struct {
	ProviderID string
	// Total counts them all; Workflows holds the newest ones.
	Total     int
	Workflows []Dependent
}

// DependentStore finds the workflows by the providers of their current version.
type DependentStore interface {
	// Dependents has no entry for a provider that no workflow uses, and at most
	// perProvider workflows for each of the others.
	Dependents(ctx context.Context, userID uuid.UUID, providerIDs []string, perProvider int) ([]Dependents, error)
}

// Dependents returns the workflows of the user that use each of the providers.
func (s *Service) Dependents(ctx context.Context, userID uuid.UUID, providerIDs []string) ([]Dependents, error) {
	if len(providerIDs) > maxProviders {
		return nil, apperr.New(apperr.RequestInvalid, "At most 100 providers are asked at once.")
	}
	if len(providerIDs) == 0 {
		return nil, nil
	}
	list, err := s.store.Dependents(ctx, userID, providerIDs, MaxDependents)
	if err != nil {
		return nil, storeError(err)
	}
	return list, nil
}
