-- name: CreateEmailConfirmation :exec
INSERT INTO email_confirmations (id, user_id, token_hash, expires_at)
VALUES ($1, $2, $3, $4);

-- name: ConfirmEmail :one
-- One statement, so that a failure never consumes the token without confirming the account.
-- Deleting the row is what makes a token usable once.
WITH consumed AS (
    DELETE FROM email_confirmations
    WHERE token_hash = sqlc.arg(token_hash) AND expires_at > sqlc.arg(now)
    RETURNING user_id
)
UPDATE users
SET email_confirmed_at = COALESCE(users.email_confirmed_at, sqlc.arg(now)), updated_at = sqlc.arg(now)
FROM consumed
WHERE users.id = consumed.user_id
RETURNING users.id;
