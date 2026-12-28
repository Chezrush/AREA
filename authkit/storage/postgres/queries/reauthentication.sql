-- name: GetSessionAuthenticatedAt :one
-- Opening a session is a proof of identity: it counts until another one is given.
SELECT COALESCE(reauthenticated_at, created_at)::timestamptz AS authenticated_at
FROM sessions
WHERE token_hash = sqlc.arg(token_hash);

-- name: ReauthenticateSession :execrows
-- Changes nothing when the session has been closed or has expired meanwhile.
UPDATE sessions
SET reauthenticated_at = sqlc.arg(now)::timestamptz
WHERE token_hash = sqlc.arg(token_hash) AND expires_at > sqlc.arg(now)::timestamptz;
