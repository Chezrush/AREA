-- name: ListRuns :many
-- Keyset pagination: rows strictly after the cursor (created_at, id), newest
-- first, read through idx_runs_user_id_created_at_id. CountRuns has the same filters.
SELECT id, workflow_id, workflow_version_id, status, trigger_outputs, error_code,
       created_at, started_at, finished_at, next_retry_at, replay_of,
       COALESCE((SELECT s.node_id FROM run_steps s
                 WHERE s.run_id = runs.id AND s.status = 'failed' LIMIT 1), '')::text AS failed_node_id,
       COALESCE((SELECT s.node_id FROM run_steps s
                 WHERE s.run_id = runs.id AND s.status <> 'skipped'
                 ORDER BY s.created_at DESC, s.id DESC LIMIT 1), '')::text AS last_node_id
FROM runs
WHERE user_id = sqlc.arg(user_id)
  AND (sqlc.narg(workflow_id)::uuid IS NULL OR workflow_id = sqlc.narg(workflow_id)::uuid)
  AND (sqlc.narg(workflow_ids)::uuid[] IS NULL OR workflow_id = ANY (sqlc.narg(workflow_ids)::uuid[]))
  AND (sqlc.narg(statuses)::text[] IS NULL OR status = ANY (sqlc.narg(statuses)::text[]))
  AND (NOT sqlc.arg(attention)::boolean OR status = 'suspended'
       OR (status = 'failed' AND error_code = ANY (sqlc.arg(attention_codes)::text[])))
  AND (sqlc.narg(created_from)::timestamptz IS NULL OR created_at >= sqlc.narg(created_from)::timestamptz)
  AND (sqlc.narg(created_before)::timestamptz IS NULL OR created_at < sqlc.narg(created_before)::timestamptz)
  AND (sqlc.narg(after_created_at)::timestamptz IS NULL
       OR (runs.created_at, runs.id) < (sqlc.narg(after_created_at)::timestamptz, sqlc.narg(after_id)::uuid))
ORDER BY runs.created_at DESC, runs.id DESC
LIMIT sqlc.arg(row_limit);

-- name: CountRuns :one
SELECT count(*) AS total,
       count(*) FILTER (WHERE status = 'queued') AS queued,
       count(*) FILTER (WHERE status = 'running') AS running,
       count(*) FILTER (WHERE status = 'retrying') AS retrying,
       count(*) FILTER (WHERE status = 'suspended') AS suspended,
       count(*) FILTER (WHERE status = 'succeeded') AS succeeded,
       count(*) FILTER (WHERE status = 'failed') AS failed,
       count(*) FILTER (WHERE status = 'rejected') AS rejected,
       count(*) FILTER (WHERE status = 'expired') AS expired,
       count(*) FILTER (WHERE status = 'suspended'
           OR (status = 'failed' AND error_code = ANY (sqlc.arg(attention_codes)::text[]))) AS attention
FROM runs
WHERE user_id = sqlc.arg(user_id)
  AND (sqlc.narg(workflow_id)::uuid IS NULL OR workflow_id = sqlc.narg(workflow_id)::uuid)
  AND (sqlc.narg(workflow_ids)::uuid[] IS NULL OR workflow_id = ANY (sqlc.narg(workflow_ids)::uuid[]))
  AND (sqlc.narg(created_from)::timestamptz IS NULL OR created_at >= sqlc.narg(created_from)::timestamptz)
  AND (sqlc.narg(created_before)::timestamptz IS NULL OR created_at < sqlc.narg(created_before)::timestamptz);

-- name: GetRun :one
SELECT id, workflow_id, workflow_version_id, status, trigger_outputs, error_code,
       created_at, started_at, finished_at, next_retry_at, replay_of,
       COALESCE((SELECT s.node_id FROM run_steps s
                 WHERE s.run_id = runs.id AND s.status = 'failed' LIMIT 1), '')::text AS failed_node_id,
       COALESCE((SELECT s.node_id FROM run_steps s
                 WHERE s.run_id = runs.id AND s.status <> 'skipped'
                 ORDER BY s.created_at DESC, s.id DESC LIMIT 1), '')::text AS last_node_id
FROM runs
WHERE runs.id = $1 AND runs.user_id = $2;

-- name: ListRunSteps :many
SELECT node_id, status, attempt, inputs, outputs, error_code, started_at, finished_at,
       skipped_reason, provider_status, provider_reason, retry_after_seconds, reused
FROM run_steps
WHERE run_id = $1
ORDER BY created_at, id;

-- name: ListRunStepAttempts :many
SELECT node_id, attempt, error_code, started_at
FROM run_step_attempts
WHERE run_id = $1
ORDER BY node_id, attempt;

-- name: GetReplay :one
SELECT id
FROM runs
WHERE replay_of = @run_id::uuid;
