-- name: CreateUser :one
INSERT INTO users (id, email, password_hash, registration_key, locale, created_at, updated_at)
VALUES (sqlc.arg(id), sqlc.arg(email), sqlc.arg(password_hash), sqlc.narg(registration_key), COALESCE(sqlc.narg(locale), 'en'), sqlc.arg(now), sqlc.arg(now))
RETURNING *;

-- name: GetUserByEmail :one
SELECT * FROM users
WHERE lower(email) = lower(sqlc.arg(email));

-- name: CompleteRegistration :exec
UPDATE users
SET registration_completed_at = sqlc.arg(now), updated_at = sqlc.arg(now)
WHERE id = sqlc.arg(id);

-- name: DeleteUnconfirmedUser :exec
-- The condition protects an account confirmed since it was read.
DELETE FROM users
WHERE id = $1 AND email_confirmed_at IS NULL;
