package app

import (
	"context"
	"errors"
	"math"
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

// PauseDependents disables the workflows of the user that use the provider, and
// returns those that were enabled.
func (s *Service) PauseDependents(ctx context.Context, userID uuid.UUID, providerID string) ([]uuid.UUID, error) {
	if providerID == "" {
		return nil, apperr.New(apperr.RequestInvalid, "A provider is required.")
	}
	// All of them: how many workflows a user has is bounded at their creation.
	list, err := s.store.Dependents(ctx, userID, []string{providerID}, math.MaxInt32)
	if err != nil {
		return nil, storeError(err)
	}
	var paused []uuid.UUID
	for _, provider := range list {
		for _, w := range provider.Workflows {
			changed, err := s.pause(ctx, userID, w)
			if err != nil {
				return nil, err
			}
			if changed {
				paused = append(paused, w.ID)
			}
		}
	}
	return paused, nil
}

// pause disables w and its hook. A workflow already paused has its hook sent
// again: an earlier call may have failed to.
func (s *Service) pause(ctx context.Context, userID uuid.UUID, w Dependent) (bool, error) {
	var current Workflow
	var err error
	if w.Enabled {
		current, err = s.store.Patch(ctx, userID, w.ID, nil, Change{Enabled: new(false)}, s.now())
	} else {
		current, err = s.store.Get(ctx, userID, w.ID)
	}
	switch {
	case errors.Is(err, ErrNotFound):
		// Deleted meanwhile, with its hook.
		return false, nil
	case err != nil:
		return false, storeError(err)
	}
	return w.Enabled, s.sendHook(ctx, current)
}
