-- name: LatestRuns :many
-- One read of idx_runs_workflow_id_created_at_id per workflow.
SELECT latest.id, latest.workflow_id, latest.workflow_version_id, latest.status, latest.created_at,
       COALESCE((SELECT s.node_id FROM run_steps s
                 WHERE s.run_id = latest.id AND s.status <> 'skipped'
                 ORDER BY s.created_at DESC, s.id DESC LIMIT 1), '')::text AS node_id
FROM unnest(sqlc.arg(workflow_ids)::uuid[]) AS asked(workflow_id)
CROSS JOIN LATERAL (
    SELECT runs.id, runs.workflow_id, runs.workflow_version_id, runs.status, runs.created_at
    FROM runs
    WHERE runs.workflow_id = asked.workflow_id AND runs.user_id = sqlc.arg(user_id)
    ORDER BY runs.created_at DESC, runs.id DESC
    LIMIT 1
) AS latest;
