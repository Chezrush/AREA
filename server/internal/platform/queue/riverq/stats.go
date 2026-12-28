package riverq

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Chezrush/AREA/server/internal/platform/queue"
)

// River has no API for these counts, and its tables are never read through sqlc. A missing
// "attempt" compares as null, so the job is not counted as a retry.
const statsQuery = `
SELECT kind,
       CASE WHEN state = 'scheduled' AND args -> 'attempt' > '1'::jsonb THEN $1::text ELSE state::text END,
       count(*),
       COALESCE(EXTRACT(EPOCH FROM now() - min(scheduled_at) FILTER (WHERE state = 'available')), 0)::float8
FROM river_job
WHERE state IN ('available', 'pending', 'running', 'scheduled', 'retryable', 'cancelled', 'discarded')
GROUP BY 1, 2
ORDER BY 1, 2`

// Stats counts the unfinished and failed jobs by kind and state. A state without job has no row.
func (q *Queue) Stats(ctx context.Context) ([]queue.JobStat, error) {
	rows, err := q.pool.Query(ctx, statsQuery, queue.StateRetryScheduled)
	if err != nil {
		return nil, fmt.Errorf("riverq: stats: %w", err)
	}
	stats, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (queue.JobStat, error) {
		var s queue.JobStat
		var seconds float64
		err := row.Scan(&s.Kind, &s.State, &s.Count, &seconds)
		s.OldestAge = max(time.Duration(seconds*float64(time.Second)), 0)
		return s, err //nolint:wrapcheck // wrapped where CollectRows returns
	})
	if err != nil {
		return nil, fmt.Errorf("riverq: stats: %w", err)
	}
	return stats, nil
}
