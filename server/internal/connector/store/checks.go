package store

import (
	"context"
	"fmt"
	"uuid"

	"github.com/Chezrush/AREA/server/internal/connector/app"
	"github.com/Chezrush/AREA/server/internal/connector/store/db"
)

// Statuses returns the status of the connections of userID to these providers.
// A provider without a connection is left out.
func (s *Store) Statuses(ctx context.Context, userID uuid.UUID, providerIDs []string) (map[string]app.Status, error) {
	rows, err := s.queries.ListConnectionStatuses(ctx, db.ListConnectionStatusesParams{UserID: id(userID), ProviderIds: providerIDs})
	if err != nil {
		return nil, fmt.Errorf("list connection statuses: %w", err)
	}
	statuses := make(map[string]app.Status, len(rows))
	for _, row := range rows {
		statuses[row.ProviderID] = app.Status(row.Status)
	}
	return statuses, nil
}
