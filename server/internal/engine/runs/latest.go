package runs

import (
	"context"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Chezrush/AREA/server/internal/engine/store/db"
)

// MaxLatest is how many workflows one Latest may name.
const MaxLatest = 1000

// Latest is the newest run of a workflow.
type Latest struct {
	ID, WorkflowID, WorkflowVersionID uuid.UUID
	Status                            string
	CreatedAt                         time.Time
	NodeID                            string // last node started, empty before the first
}

// Latest returns the newest run of each of these workflows of the user. A
// workflow without a run is left out.
func (s *Store) Latest(ctx context.Context, userID uuid.UUID, workflowIDs []uuid.UUID) ([]Latest, error) {
	ids := make([]pgtype.UUID, len(workflowIDs))
	for i, id := range workflowIDs {
		ids[i] = pgUUID(id)
	}
	rows, err := db.New(s.db).LatestRuns(ctx, db.LatestRunsParams{UserID: pgUUID(userID), WorkflowIds: ids})
	if err != nil {
		return nil, fmt.Errorf("runs: latest: %w", err)
	}
	latest := make([]Latest, len(rows))
	for i, r := range rows {
		latest[i] = Latest{
			ID: r.ID.Bytes, WorkflowID: r.WorkflowID.Bytes, WorkflowVersionID: r.WorkflowVersionID.Bytes,
			Status: r.Status, CreatedAt: r.CreatedAt.Time, NodeID: r.NodeID,
		}
	}
	return latest, nil
}
