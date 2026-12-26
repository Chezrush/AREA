-- name: UpsertHook :one
-- Returns no row for a stale revision or another user's hook.
-- Enabling the hook again or changing its trigger clears the cursor and polls
-- within 30 s, never sooner, so that toggling a workflow cannot force polls: events before the new baseline are missed. The bumped cursor_version
-- voids the result of a poll already in flight.
INSERT INTO hooks AS h (id, workflow_id, revision, user_id, workflow_version_id, trigger_node_id,
                        provider_id, trigger_id, connection_id, params, enabled, poll_interval, next_poll_at)
VALUES (@id, @workflow_id, @revision, @user_id, @workflow_version_id, @trigger_node_id,
        @provider_id, @trigger_id, @connection_id, @params, @enabled, @poll_interval, @now)
ON CONFLICT ON CONSTRAINT uq_hooks_workflow_id DO UPDATE SET
    revision            = excluded.revision,
    workflow_version_id = excluded.workflow_version_id,
    trigger_node_id     = excluded.trigger_node_id,
    provider_id         = excluded.provider_id,
    trigger_id          = excluded.trigger_id,
    connection_id       = excluded.connection_id,
    params              = excluded.params,
    enabled             = excluded.enabled,
    poll_interval       = excluded.poll_interval,
    cursor              = CASE
        WHEN (excluded.enabled AND NOT h.enabled)
          OR (h.trigger_node_id, h.provider_id, h.trigger_id, h.connection_id, h.params)
             IS DISTINCT FROM
             (excluded.trigger_node_id, excluded.provider_id, excluded.trigger_id, excluded.connection_id, excluded.params)
        THEN NULL ELSE h.cursor END,
    cursor_version      = CASE
        WHEN (excluded.enabled AND NOT h.enabled)
          OR (h.trigger_node_id, h.provider_id, h.trigger_id, h.connection_id, h.params)
             IS DISTINCT FROM
             (excluded.trigger_node_id, excluded.provider_id, excluded.trigger_id, excluded.connection_id, excluded.params)
        THEN h.cursor_version + 1 ELSE h.cursor_version END,
    next_poll_at        = CASE
        WHEN (excluded.enabled AND NOT h.enabled)
          OR (h.trigger_node_id, h.provider_id, h.trigger_id, h.connection_id, h.params)
             IS DISTINCT FROM
             (excluded.trigger_node_id, excluded.provider_id, excluded.trigger_id, excluded.connection_id, excluded.params)
        THEN LEAST(h.next_poll_at, @soon::timestamptz) ELSE h.next_poll_at END,
    updated_at          = @now
WHERE h.revision < excluded.revision AND h.user_id = excluded.user_id
RETURNING id;

-- name: GetHookIDByWorkflow :one
SELECT id FROM hooks WHERE workflow_id = sqlc.arg(workflow_id) AND user_id = sqlc.arg(user_id);

-- name: ClaimDueHooks :many
-- SKIP LOCKED lets several schedulers share the due hooks without waiting on
-- each other or taking the same one.
WITH due AS (
    SELECT id FROM hooks
    WHERE enabled AND next_poll_at <= sqlc.arg(now)::timestamptz
    ORDER BY next_poll_at
    LIMIT sqlc.arg(batch)::int
    FOR UPDATE SKIP LOCKED
)
UPDATE hooks AS h
SET next_poll_at = sqlc.arg(now)::timestamptz + h.poll_interval
FROM due
WHERE h.id = due.id
RETURNING h.id;

-- name: GetHookForPoll :one
SELECT enabled, user_id, connection_id, provider_id, trigger_id, params, cursor, cursor_version
FROM hooks
WHERE id = $1;

-- name: AdvanceCursor :one
-- Optimistic check: no row when the cursor moved or the hook was disabled
-- since it was read. A full page asks the scheduler for the next one now.
UPDATE hooks
SET cursor         = sqlc.arg(cursor),
    cursor_version = cursor_version + 1,
    next_poll_at   = CASE WHEN sqlc.arg(has_more)::boolean THEN sqlc.arg(now)::timestamptz ELSE next_poll_at END,
    updated_at     = sqlc.arg(now)::timestamptz
WHERE id = sqlc.arg(id) AND cursor_version = sqlc.arg(cursor_version) AND enabled
RETURNING user_id, workflow_id, workflow_version_id, trigger_node_id;
