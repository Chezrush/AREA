-- name: ListRuns :many
-- Keyset pagination: rows strictly after the cursor (created_at, id), newest
-- first, read through idx_runs_user_id_created_at_id.
SELECT id, workflow_id, workflow_version_id, status, trigger_outputs, error_code,
       created_at, started_at, finished_at,
       COALESCE((SELECT s.node_id FROM run_steps s
                 WHERE s.run_id = runs.id AND s.status = 'failed' LIMIT 1), '')::text AS failed_node_id
FROM runs
WHERE user_id = sqlc.arg(user_id)
  AND (sqlc.narg(workflow_id)::uuid IS NULL OR workflow_id = sqlc.narg(workflow_id)::uuid)
  AND (sqlc.narg(after_created_at)::timestamptz IS NULL
       OR (runs.created_at, runs.id) < (sqlc.narg(after_created_at)::timestamptz, sqlc.narg(after_id)::uuid))
ORDER BY runs.created_at DESC, runs.id DESC
LIMIT sqlc.arg(row_limit);

-- name: GetRun :one
SELECT id, workflow_id, workflow_version_id, status, trigger_outputs, error_code,
       created_at, started_at, finished_at,
       COALESCE((SELECT s.node_id FROM run_steps s
                 WHERE s.run_id = runs.id AND s.status = 'failed' LIMIT 1), '')::text AS failed_node_id
FROM runs
WHERE runs.id = $1 AND runs.user_id = $2;

-- name: ListRunSteps :many
SELECT node_id, status, attempt, inputs, outputs, error_code, started_at, finished_at
FROM run_steps
WHERE run_id = $1
ORDER BY created_at, id;
