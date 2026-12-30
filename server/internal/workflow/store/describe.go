package store

import (
	"context"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Chezrush/AREA/server/internal/workflow/app"
	"github.com/Chezrush/AREA/server/internal/workflow/store/db"
)

// Describe returns the versions of the user among versionIDs, without the
// parameters of their nodes, and the name of each workflow.
func (s *Store) Describe(ctx context.Context, userID uuid.UUID, versionIDs []uuid.UUID) ([]app.Version, map[uuid.UUID]string, error) {
	ids := make([]pgtype.UUID, len(versionIDs))
	for i, v := range versionIDs {
		ids[i] = id(v)
	}
	rows, err := s.queries.DescribeWorkflowVersions(ctx, db.DescribeWorkflowVersionsParams{Ids: ids, UserID: id(userID)})
	if err != nil {
		return nil, nil, fmt.Errorf("describe workflow versions: %w", err)
	}
	versions, names := make([]app.Version, len(rows)), make(map[uuid.UUID]string, len(rows))
	for i, row := range rows {
		graph, err := decode(row.Outline)
		if err != nil {
			return nil, nil, err
		}
		versions[i] = app.Version{ID: row.ID.Bytes, WorkflowID: row.WorkflowID.Bytes, Number: row.Version, Graph: graph}
		names[row.WorkflowID.Bytes] = row.Name
	}
	return versions, names, nil
}

// FindByName returns the workflows of the user whose name contains text, newest first.
func (s *Store) FindByName(ctx context.Context, userID uuid.UUID, text string, limit int) ([]uuid.UUID, error) {
	rows, err := s.queries.FindWorkflowsByName(ctx, db.FindWorkflowsByNameParams{
		UserID: id(userID), Search: text, RowLimit: int32(limit), //nolint:gosec // G115: app bounds it
	})
	if err != nil {
		return nil, fmt.Errorf("find workflows by name: %w", err)
	}
	found := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		found[i] = row.Bytes
	}
	return found, nil
}
