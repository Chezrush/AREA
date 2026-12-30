-- name: GetHookForEvents :one
SELECT id, enabled, user_id, workflow_id, workflow_version_id, trigger_node_id
FROM hooks
WHERE id = $1
FOR SHARE;

-- name: GetHookOfWorkflow :one
SELECT id
FROM hooks
WHERE workflow_id = $1 AND user_id = $2
FOR SHARE;

-- name: InsertHookEvent :one
INSERT INTO hook_events (id, hook_id, external_id, occurred_at, outputs)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT ON CONSTRAINT uq_hook_events_hook_id_external_id DO NOTHING
RETURNING id;

-- name: InsertDemandEvent :one
-- The event of a run that a user asked for: no provider sent it, and no poll finds its external id.
INSERT INTO hook_events (id, hook_id, external_id, occurred_at, outputs)
VALUES (@id, @hook_id, 'demand:' || @run_id::uuid, now(), @outputs)
RETURNING id;

-- name: InsertRun :exec
-- The provider is that of the hook when the event arrived: the hook may change later.
INSERT INTO runs (id, workflow_id, workflow_version_id, user_id, hook_event_id, trigger_outputs, trace_id, trigger_provider_id)
VALUES ($1, $2, $3, $4, $5, $6, sqlc.narg(trace_id),
        (SELECT h.provider_id FROM hooks h JOIN hook_events e ON e.hook_id = h.id WHERE e.id = $5));

-- name: TakeStartKey :execrows
-- No row when a run was already started with this key. A request that takes it at the same time is
-- waited for.
INSERT INTO run_start_keys (user_id, key, run_id)
VALUES ($1, $2, $3)
ON CONFLICT ON CONSTRAINT pk_run_start_keys DO NOTHING;

-- name: GetRunStartedWith :one
SELECT r.id, r.workflow_id, r.trigger_outputs
FROM run_start_keys k
JOIN runs r ON r.id = k.run_id
WHERE k.user_id = $1 AND k.key = $2;
