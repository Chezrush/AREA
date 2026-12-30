package store

import (
	"context"
	"fmt"
	"slices"
	"uuid"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Chezrush/AREA/server/internal/workflow/app"
	"github.com/Chezrush/AREA/server/internal/workflow/store/db"
)

// Overviews returns every workflow of the user without its graph, newest first,
// and whether its texts contain search.
func (s *Store) Overviews(ctx context.Context, userID uuid.UUID, search string) ([]app.Overview, error) {
	rows, err := s.queries.ListWorkflowOverviews(ctx, db.ListWorkflowOverviewsParams{UserID: id(userID), Search: search})
	if err != nil {
		return nil, fmt.Errorf("list workflow overviews: %w", err)
	}
	list := make([]app.Overview, len(rows))
	for i, row := range rows {
		var providers []string
		for _, provider := range row.ProviderIds {
			if !slices.Contains(providers, provider) {
				providers = append(providers, provider)
			}
		}
		list[i] = app.Overview{
			ID: row.ID.Bytes, VersionID: row.VersionID.Bytes, Matches: row.Matches, Enabled: row.Enabled, CreatedAt: row.CreatedAt.Time.UTC(), ProviderIDs: providers,
		}
	}
	return list, nil
}

// List returns these workflows of the user, newest first.
func (s *Store) List(ctx context.Context, userID uuid.UUID, ids []uuid.UUID) ([]app.Workflow, error) {
	wanted := make([]pgtype.UUID, len(ids))
	for i := range ids {
		wanted[i] = id(ids[i])
	}
	rows, err := s.queries.ListWorkflows(ctx, db.ListWorkflowsParams{UserID: id(userID), Ids: wanted})
	if err != nil {
		return nil, fmt.Errorf("list workflows: %w", err)
	}
	list := make([]app.Workflow, len(rows))
	for i, row := range rows {
		if list[i], err = workflow(row.Workflow, row.WorkflowVersion); err != nil {
			return nil, err
		}
	}
	return list, nil
}
