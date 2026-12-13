-- name: CreateSession :exec
INSERT INTO sessions (id, user_id, token_hash, expires_at)
VALUES ($1, $2, $3, $4);

-- name: GetSessionUser :one
-- The password hash is left out on purpose: this runs on every authenticated request.
SELECT users.id, users.email, users.email_confirmed_at, users.created_at, sessions.expires_at
FROM sessions
JOIN users ON users.id = sessions.user_id
WHERE sessions.token_hash = sqlc.arg(token_hash) AND sessions.expires_at > sqlc.arg(now);

-- name: DeleteSession :execrows
DELETE FROM sessions
WHERE token_hash = $1;
