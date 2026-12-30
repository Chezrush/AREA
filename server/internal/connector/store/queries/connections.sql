-- name: UpsertConnection :one
-- Connecting the same provider again keeps the connection, so that workflows that name it still work.
INSERT INTO connections (id, user_id, provider_id, account_id, account_label, scopes, status_changed_at, created_at, updated_at)
VALUES (
    sqlc.arg(id), sqlc.arg(user_id), sqlc.arg(provider_id), sqlc.narg(account_id), sqlc.narg(account_label),
    COALESCE(sqlc.narg(scopes)::text[], '{}'), sqlc.arg(now), sqlc.arg(now), sqlc.arg(now)
)
ON CONFLICT (user_id, provider_id) DO UPDATE
SET status = 'connected', status_reason = NULL,
    status_changed_at = CASE WHEN connections.status = 'connected' THEN connections.status_changed_at ELSE excluded.status_changed_at END,
    account_id = excluded.account_id, account_label = excluded.account_label,
    scopes = excluded.scopes, updated_at = excluded.updated_at
RETURNING *;

-- name: SaveTokens :exec
-- For a new authorization only: it replaces both tokens. A refresh needs its own query, which keeps
-- the refresh token the provider did not send again and serialises concurrent refreshes.
INSERT INTO connection_tokens (connection_id, key_id, access_token, refresh_token, secret, expires_at, updated_at)
VALUES (
    sqlc.arg(connection_id), sqlc.arg(key_id), sqlc.arg(access_token), sqlc.narg(refresh_token),
    sqlc.narg(secret), sqlc.narg(expires_at), sqlc.arg(now)
)
ON CONFLICT (connection_id) DO UPDATE
SET key_id = excluded.key_id, access_token = excluded.access_token, refresh_token = excluded.refresh_token,
    secret = excluded.secret, expires_at = excluded.expires_at, updated_at = excluded.updated_at;

-- name: GetTokens :one
-- Scoped by user: a connection is never read for someone else.
SELECT connections.id, connections.status, connections.account_id, connection_tokens.key_id, connection_tokens.access_token,
    connection_tokens.refresh_token, connection_tokens.expires_at, connection_tokens.secret
FROM connections
JOIN connection_tokens ON connection_tokens.connection_id = connections.id
WHERE connections.user_id = sqlc.arg(user_id) AND connections.provider_id = sqlc.arg(provider_id);

-- name: LockTokens :one
-- Holds the connection until the end of the transaction, so that two refreshes never run at once:
-- a provider that rotates the refresh token would refuse the second one.
SELECT connections.id, connections.status, connections.account_id, connection_tokens.key_id, connection_tokens.access_token,
    connection_tokens.refresh_token, connection_tokens.expires_at, connection_tokens.secret
FROM connections
JOIN connection_tokens ON connection_tokens.connection_id = connections.id
WHERE connections.user_id = sqlc.arg(user_id) AND connections.provider_id = sqlc.arg(provider_id)
FOR NO KEY UPDATE;

-- name: SaveRefreshedTokens :exec
-- A provider that does not send a new refresh token keeps the current one valid.
UPDATE connection_tokens
SET key_id = sqlc.arg(key_id), access_token = sqlc.arg(access_token),
    refresh_token = COALESCE(sqlc.narg(refresh_token), refresh_token), expires_at = sqlc.narg(expires_at),
    updated_at = sqlc.arg(now)
WHERE connection_id = sqlc.arg(connection_id);

-- name: MarkNeedsReauth :exec
-- The first loss is the one to tell: a later one changes neither its reason nor its time.
UPDATE connections
SET status = 'needs_reauth', status_reason = sqlc.arg(reason)::text, status_changed_at = sqlc.arg(now), updated_at = sqlc.arg(now)
WHERE id = sqlc.arg(id) AND status <> 'needs_reauth';

-- name: GetConnection :one
SELECT *
FROM connections
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id);

-- name: ListConnections :many
-- Oldest first: identifiers are UUIDv7, ordered by creation.
SELECT *
FROM connections
WHERE user_id = sqlc.arg(user_id) AND (sqlc.narg(after)::uuid IS NULL OR id > sqlc.narg(after)::uuid)
    AND (sqlc.narg(provider_id)::text IS NULL OR provider_id = sqlc.narg(provider_id)::text)
ORDER BY id
LIMIT sqlc.arg(page_size);

-- name: LockConnection :one
-- Waits for a refresh that is running, so that the tokens read are the last ones.
SELECT connections.provider_id, connections.id, connections.status, connections.account_id, connection_tokens.key_id,
    connection_tokens.access_token, connection_tokens.refresh_token, connection_tokens.expires_at, connection_tokens.secret
FROM connections
JOIN connection_tokens ON connection_tokens.connection_id = connections.id
WHERE connections.id = sqlc.arg(id) AND connections.user_id = sqlc.arg(user_id)
FOR UPDATE;

-- name: DeleteConnection :exec
-- Its tokens leave with it (ON DELETE CASCADE).
DELETE FROM connections
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id);
