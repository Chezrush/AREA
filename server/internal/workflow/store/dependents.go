package store

import (
	"context"
	"fmt"
	"uuid"

	"github.com/Chezrush/AREA/server/internal/workflow/app"
	"github.com/Chezrush/AREA/server/internal/workflow/store/db"
)

// Dependents returns the workflows of the user that use each provider.
func (s *Store) Dependents(ctx context.Context, userID uuid.UUID, providerIDs []string, perProvider int) ([]app.Dependents, error) {
	rows, err := s.queries.ListDependents(ctx, db.ListDependentsParams{UserID: id(userID), ProviderIds: providerIDs, PerProvider: int64(perProvider)})
	if err != nil {
		return nil, fmt.Errorf("list dependents: %w", err)
	}
	var list []app.Dependents
	for _, row := range rows {
		// The rows of a provider follow each other.
		if len(list) == 0 || list[len(list)-1].ProviderID != row.ProviderID {
			list = append(list, app.Dependents{ProviderID: row.ProviderID, Total: int(row.Total)})
		}
		last := &list[len(list)-1]
		last.Workflows = append(last.Workflows, app.Dependent{ID: row.ID.Bytes, Name: row.Name, Enabled: row.Enabled})
	}
	return list, nil
}
