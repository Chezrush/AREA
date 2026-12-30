-- name: GetRunForStep :one
-- The idempotency keys of a replay are those of its original: a reaction whose answer was lost there
-- is not sent twice.
SELECT status, user_id, workflow_version_id, trigger_outputs, COALESCE(first_run_id, id)::uuid AS key_run_id
FROM runs
WHERE id = $1;

-- name: LockRun :one
-- Held until the step is stored: two executions of a step go one after the other.
SELECT status
FROM runs
WHERE id = $1
FOR NO KEY UPDATE;

-- name: GetStep :one
SELECT status, attempt
FROM run_steps
WHERE run_id = $1 AND node_id = $2;

-- name: ListStepOutputs :many
-- The values published so far, for the references of the next nodes.
SELECT node_id, outputs
FROM run_steps
WHERE run_id = $1 AND status = 'succeeded';

-- name: SaveStep :exec
-- A finished step is never written again.
INSERT INTO run_steps (id, run_id, node_id, status, attempt, inputs, outputs, error_code, started_at, finished_at, provider_id,
                       provider_status, provider_reason, retry_after_seconds)
VALUES (@id, @run_id, @node_id, @status, @attempt, @inputs, @outputs, sqlc.narg(error_code), @started_at, @finished_at,
        sqlc.narg(provider_id), sqlc.narg(provider_status), sqlc.narg(provider_reason), sqlc.narg(retry_after_seconds))
ON CONFLICT ON CONSTRAINT uq_run_steps_run_id_node_id DO UPDATE
SET status      = excluded.status,
    attempt     = excluded.attempt,
    inputs      = excluded.inputs,
    outputs     = excluded.outputs,
    error_code  = excluded.error_code,
    started_at  = excluded.started_at,
    finished_at = excluded.finished_at,
    -- An attempt that could not read the workflow does not know the provider.
    provider_id = COALESCE(excluded.provider_id, run_steps.provider_id),
    provider_status     = excluded.provider_status,
    provider_reason     = excluded.provider_reason,
    retry_after_seconds = excluded.retry_after_seconds
WHERE run_steps.status NOT IN ('succeeded', 'failed', 'skipped');

-- name: SaveStepAttempt :exec
INSERT INTO run_step_attempts (id, run_id, node_id, attempt, error_code, started_at)
VALUES (@id, @run_id, @node_id, @attempt, sqlc.narg(error_code), @started_at)
ON CONFLICT ON CONSTRAINT uq_run_step_attempts_run_id_node_id_attempt DO NOTHING;

-- name: SkipSteps :exec
-- The nodes that this run will never reach. A step already recorded stays as it is.
INSERT INTO run_steps (id, run_id, node_id, status, skipped_reason)
SELECT unnest(@ids::uuid[]), @run_id, unnest(@node_ids::text[]), 'skipped', @reason::text
ON CONFLICT ON CONSTRAINT uq_run_steps_run_id_node_id DO NOTHING;

-- name: StartRun :exec
UPDATE runs
SET status = 'running', started_at = COALESCE(started_at, @now), next_retry_at = NULL
WHERE id = @id AND status IN ('queued', 'retrying');

-- name: FinishRun :one
-- A finished run is immutable: its trigger refuses any later change. No row
-- means the run had already finished.
UPDATE runs
SET status      = @status,
    error_code  = sqlc.narg(error_code),
    started_at  = COALESCE(started_at, @now),
    finished_at = @now,
    next_retry_at = NULL
WHERE id = @id AND status NOT IN ('succeeded', 'failed', 'rejected', 'expired')
RETURNING created_at, trace_id;

-- name: MarkRunRetrying :exec
UPDATE runs
SET status = 'retrying', started_at = COALESCE(started_at, @now), next_retry_at = @next_retry_at
WHERE id = @id AND status IN ('queued', 'running', 'retrying');
