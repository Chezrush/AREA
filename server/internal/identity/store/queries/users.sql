-- name: CreateUser :one
INSERT INTO users (id, email, password_hash, registration_key, created_at, updated_at)
VALUES (sqlc.arg(id), sqlc.arg(email), sqlc.arg(password_hash), sqlc.narg(registration_key), sqlc.arg(now), sqlc.arg(now))
RETURNING *;

-- name: GetUserByEmail :one
SELECT * FROM users
WHERE lower(email) = lower(sqlc.arg(email));

-- name: GetAccountByEmail :one
-- The account of an address, and whether a confirmation link can still confirm it.
SELECT sqlc.embed(users),
       EXISTS (
           SELECT 1 FROM email_confirmations
           WHERE email_confirmations.user_id = users.id AND email_confirmations.expires_at > sqlc.arg(now)
       ) AS confirmation_pending
FROM users
WHERE lower(users.email) = lower(sqlc.arg(email));

-- name: CompleteRegistration :exec
UPDATE users
SET registration_completed_at = sqlc.arg(now), updated_at = sqlc.arg(now)
WHERE id = sqlc.arg(id);

-- name: DeleteUnconfirmedUser :exec
-- The condition protects an account confirmed since it was read.
DELETE FROM users
WHERE id = $1 AND email_confirmed_at IS NULL;
