-- name: KeepDeadLetter :exec
INSERT INTO dead_letters (id, run_id, user_id, node_id, created_at)
SELECT @id, runs.id, runs.user_id, @node_id, @created_at
FROM runs
WHERE runs.id = @run_id;

-- name: ListDeadLetters :many
-- Keyset pagination: rows strictly after the cursor (created_at, id), newest first. The inputs are
-- left to GetDeadLetter: a page of them could exceed the gRPC message limit.
SELECT d.id, d.run_id, r.workflow_id, r.workflow_version_id, d.node_id, d.created_at,
       d.replay_run_id, d.replayed_at,
       s.attempt, s.error_code, s.provider_status, s.provider_reason, s.retry_after_seconds
FROM dead_letters d
JOIN runs r ON r.id = d.run_id
JOIN run_steps s ON s.run_id = d.run_id AND s.node_id = d.node_id
WHERE d.user_id = sqlc.arg(user_id)
  AND (sqlc.narg(replayed)::boolean IS NULL OR (d.replay_run_id IS NOT NULL) = sqlc.narg(replayed)::boolean)
  AND (sqlc.narg(after_created_at)::timestamptz IS NULL
       OR (d.created_at, d.id) < (sqlc.narg(after_created_at)::timestamptz, sqlc.narg(after_id)::uuid))
ORDER BY d.created_at DESC, d.id DESC
LIMIT sqlc.arg(row_limit);

-- name: GetDeadLetter :one
SELECT d.id, d.run_id, r.workflow_id, r.workflow_version_id, d.node_id, d.created_at,
       d.replay_run_id, d.replayed_at,
       s.attempt, s.error_code, s.provider_status, s.provider_reason, s.retry_after_seconds,
       s.inputs
FROM dead_letters d
JOIN runs r ON r.id = d.run_id
JOIN run_steps s ON s.run_id = d.run_id AND s.node_id = d.node_id
WHERE d.id = $1 AND d.user_id = $2;
