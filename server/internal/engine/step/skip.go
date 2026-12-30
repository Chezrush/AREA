package step

import (
	"context"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Chezrush/AREA/server/internal/engine/remote"
	"github.com/Chezrush/AREA/server/internal/engine/store/db"
)

// Why a node is skipped (ck_run_steps_skipped_reason).
const (
	skippedPreviousFailed = "previous_failed"
	skippedBranchNotTaken = "branch_not_taken"
)

// skipped lists the nodes that the result of nodeID rules out, and why: all that
// follow a failure, or the branch that a condition did not take.
func skipped(v remote.Version, nodeID string, res result) ([]string, string) {
	if res.failCode != "" {
		return following(v, nodeID, everyBranch), skippedPreviousFailed
	}
	if res.branch == 0 {
		return nil, ""
	}
	return following(v, nodeID, func(b remote.Branch) bool { return b != res.branch }), skippedBranchNotTaken
}

// following lists the nodes reached from id by the edges that leave it on a
// branch wanted, in the order they would run.
func following(v remote.Version, id string, wanted func(remote.Branch) bool) []string {
	var nodes []string
	seen := map[string]bool{id: true}
	var walk func(from string, wanted func(remote.Branch) bool)
	walk = func(from string, wanted func(remote.Branch) bool) {
		for _, e := range v.Edges {
			if e.From != from || !wanted(e.Branch) || seen[e.To] {
				continue
			}
			seen[e.To] = true
			nodes = append(nodes, e.To)
			walk(e.To, everyBranch)
		}
	}
	walk(id, wanted)
	return nodes
}

func everyBranch(remote.Branch) bool { return true }

// skip records the nodes that the run will not reach.
func skip(ctx context.Context, q *db.Queries, runID uuid.UUID, nodes []string, reason string) error {
	if len(nodes) == 0 {
		return nil
	}
	ids := make([]pgtype.UUID, len(nodes))
	for i := range ids {
		ids[i] = pgUUID(uuid.NewV7())
	}
	if err := q.SkipSteps(ctx, db.SkipStepsParams{Ids: ids, RunID: pgUUID(runID), NodeIds: nodes, Reason: reason}); err != nil {
		return fmt.Errorf("step: skip the next steps: %w", err)
	}
	return nil
}
