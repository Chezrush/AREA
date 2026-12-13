-- name: UpsertConnection :one
-- Connecting the same provider again keeps the connection, so that workflows that name it still work.
INSERT INTO connections (id, user_id, provider_id, account_id, account_label, scopes, created_at, updated_at)
VALUES (
    sqlc.arg(id), sqlc.arg(user_id), sqlc.arg(provider_id), sqlc.narg(account_id), sqlc.narg(account_label),
    COALESCE(sqlc.narg(scopes)::text[], '{}'), sqlc.arg(now), sqlc.arg(now)
)
ON CONFLICT (user_id, provider_id) DO UPDATE
SET status = 'connected', account_id = excluded.account_id, account_label = excluded.account_label,
    scopes = excluded.scopes, updated_at = excluded.updated_at
RETURNING *;

-- name: SaveTokens :exec
-- For a new authorization only: it replaces both tokens. A refresh needs its own query, which keeps
-- the refresh token the provider did not send again and serialises concurrent refreshes.
INSERT INTO connection_tokens (connection_id, key_id, access_token, refresh_token, expires_at, updated_at)
VALUES (
    sqlc.arg(connection_id), sqlc.arg(key_id), sqlc.arg(access_token), sqlc.narg(refresh_token),
    sqlc.narg(expires_at), sqlc.arg(now)
)
ON CONFLICT (connection_id) DO UPDATE
SET key_id = excluded.key_id, access_token = excluded.access_token, refresh_token = excluded.refresh_token,
    expires_at = excluded.expires_at, updated_at = excluded.updated_at;

-- name: GetTokens :one
-- Scoped by user: a connection is never read for someone else.
SELECT connections.id, connections.status, connections.account_id, connection_tokens.key_id, connection_tokens.access_token,
    connection_tokens.refresh_token, connection_tokens.expires_at
FROM connections
JOIN connection_tokens ON connection_tokens.connection_id = connections.id
WHERE connections.user_id = sqlc.arg(user_id) AND connections.provider_id = sqlc.arg(provider_id);
