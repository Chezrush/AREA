-- name: CreateSession :exec
-- A new session is a login, whatever checked who the user is. One statement, so that the time of
-- the last login is that of a session that exists.
WITH login AS (
    UPDATE users SET last_login_at = sqlc.arg(now) WHERE users.id = sqlc.arg(user_id)
)
INSERT INTO sessions (id, user_id, token_hash, expires_at, created_at, last_used_at,
                      back_office, aal, second_factor_at, second_factor_method)
VALUES (sqlc.arg(id), sqlc.arg(user_id), sqlc.arg(token_hash), sqlc.arg(expires_at), sqlc.arg(now), sqlc.arg(now),
        sqlc.arg(back_office), sqlc.arg(aal), sqlc.narg(second_factor_at), sqlc.narg(second_factor_method));

-- name: GetSessionUser :one
-- The password hash is left out on purpose: this runs on every authenticated request.
SELECT users.id, users.email, users.email_confirmed_at, users.created_at, sessions.expires_at,
       sessions.created_at AS opened_at, sessions.last_used_at, sessions.back_office,
       sessions.aal, sessions.second_factor_at, sessions.second_factor_method
FROM sessions
JOIN users ON users.id = sessions.user_id
WHERE sessions.token_hash = sqlc.arg(token_hash) AND sessions.expires_at > sqlc.arg(now);

-- name: UseSession :execrows
-- Changes nothing when the session has been closed or has expired meanwhile.
UPDATE sessions
SET last_used_at = sqlc.arg(now), expires_at = sqlc.arg(expires_at)
WHERE token_hash = sqlc.arg(token_hash) AND expires_at > sqlc.arg(now);

-- name: DeleteSession :execrows
DELETE FROM sessions
WHERE token_hash = $1;
