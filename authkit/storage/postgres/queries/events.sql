-- name: CreateOutboxEvent :one
-- No row: an event of this kind already has this key.
INSERT INTO outbox_events (id, kind, dedup_key, user_id, data, occurred_at)
VALUES (sqlc.arg(id), sqlc.arg(kind), sqlc.arg(dedup_key), sqlc.arg(user_id), sqlc.arg(data), sqlc.arg(occurred_at))
ON CONFLICT (kind, dedup_key) DO NOTHING
RETURNING id;

-- name: GetOutboxEvent :one
SELECT sqlc.embed(outbox_events), users.email, users.locale
FROM outbox_events
JOIN users ON users.id = outbox_events.user_id
WHERE outbox_events.id = sqlc.arg(id);

-- name: MarkOutboxEventHandled :exec
UPDATE outbox_events SET handled_at = sqlc.arg(now)::timestamptz
WHERE id = sqlc.arg(id) AND handled_at IS NULL;
