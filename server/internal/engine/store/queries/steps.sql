-- name: GetRunForStep :one
SELECT status, user_id, workflow_version_id, trigger_outputs
FROM runs
WHERE id = $1;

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
INSERT INTO run_steps (id, run_id, node_id, status, attempt, inputs, outputs, error_code, started_at, finished_at)
VALUES (@id, @run_id, @node_id, @status, @attempt, @inputs, @outputs, sqlc.narg(error_code), @started_at, @finished_at)
ON CONFLICT ON CONSTRAINT uq_run_steps_run_id_node_id DO UPDATE
SET status      = excluded.status,
    attempt     = excluded.attempt,
    inputs      = excluded.inputs,
    outputs     = excluded.outputs,
    error_code  = excluded.error_code,
    started_at  = excluded.started_at,
    finished_at = excluded.finished_at
WHERE run_steps.status NOT IN ('succeeded', 'failed', 'skipped');

-- name: StartRun :exec
UPDATE runs
SET status = 'running', started_at = COALESCE(started_at, @now)
WHERE id = @id AND status IN ('queued', 'retrying');

-- name: FinishRun :one
-- A finished run is immutable: its trigger refuses any later change. No row
-- means the run had already finished.
UPDATE runs
SET status      = @status,
    error_code  = sqlc.narg(error_code),
    started_at  = COALESCE(started_at, @now),
    finished_at = @now
WHERE id = @id AND status NOT IN ('succeeded', 'failed', 'rejected', 'expired')
RETURNING created_at;

-- name: MarkRunRetrying :exec
UPDATE runs
SET status = 'retrying', started_at = COALESCE(started_at, @now)
WHERE id = @id AND status IN ('queued', 'running');
