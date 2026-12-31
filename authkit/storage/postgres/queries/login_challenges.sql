-- name: CreateLoginChallenge :exec
-- The expired challenges of the account go at the same time: the table does not keep them.
WITH expired AS (
    DELETE FROM login_challenges WHERE login_challenges.user_id = sqlc.arg(user_id) AND expires_at <= sqlc.arg(now)
)
INSERT INTO login_challenges (id, token_hash, user_id, expires_at, created_at, back_office)
VALUES (sqlc.arg(id), sqlc.arg(token_hash), sqlc.arg(user_id), sqlc.arg(expires_at), sqlc.arg(now), sqlc.arg(back_office));

-- name: TryLoginChallenge :one
-- Counts the attempt before the proof is checked, so that attempts sent at once cannot pass the limit.
UPDATE login_challenges
SET attempts = attempts + 1
FROM users
WHERE users.id = login_challenges.user_id
  AND login_challenges.token_hash = sqlc.arg(token_hash)
  AND login_challenges.expires_at > sqlc.arg(now)
  AND login_challenges.attempts < sqlc.arg(max_attempts)::smallint
RETURNING login_challenges.id, login_challenges.back_office, users.id AS user_id, users.email, users.email_confirmed_at, users.created_at;

-- name: GetLoginChallenge :one
-- The same challenge, without counting an attempt.
SELECT login_challenges.id, login_challenges.back_office, users.id AS user_id, users.email, users.email_confirmed_at, users.created_at
FROM login_challenges
JOIN users ON users.id = login_challenges.user_id
WHERE login_challenges.token_hash = sqlc.arg(token_hash)
  AND login_challenges.expires_at > sqlc.arg(now)
  AND login_challenges.attempts < sqlc.arg(max_attempts)::smallint;
