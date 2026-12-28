-- name: CreateSession :exec
-- A new session is a login, whatever checked who the user is. One statement, so that the time of
-- the last login is that of a session that exists.
WITH login AS (
    UPDATE users SET last_login_at = sqlc.arg(now) WHERE users.id = sqlc.arg(user_id)
)
INSERT INTO sessions (id, user_id, token_hash, expires_at)
VALUES (sqlc.arg(id), sqlc.arg(user_id), sqlc.arg(token_hash), sqlc.arg(expires_at));

-- name: GetSessionUser :one
-- The password hash is left out on purpose: this runs on every authenticated request.
SELECT users.id, users.email, users.email_confirmed_at, users.created_at, sessions.expires_at
FROM sessions
JOIN users ON users.id = sessions.user_id
WHERE sessions.token_hash = sqlc.arg(token_hash) AND sessions.expires_at > sqlc.arg(now);

-- name: DeleteSession :execrows
DELETE FROM sessions
WHERE token_hash = $1;
