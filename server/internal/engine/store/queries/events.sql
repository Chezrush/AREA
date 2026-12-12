-- name: GetHookForEvents :one
SELECT id, enabled, user_id, workflow_id, workflow_version_id, trigger_node_id
FROM hooks
WHERE id = $1
FOR SHARE;

-- name: InsertHookEvent :one
INSERT INTO hook_events (id, hook_id, external_id, occurred_at, outputs)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT ON CONSTRAINT uq_hook_events_hook_id_external_id DO NOTHING
RETURNING id;

-- name: InsertRun :exec
INSERT INTO runs (id, workflow_id, workflow_version_id, user_id, hook_event_id, trigger_outputs)
VALUES ($1, $2, $3, $4, $5, $6);
