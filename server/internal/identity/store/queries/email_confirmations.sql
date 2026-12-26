-- name: CreateEmailConfirmation :exec
INSERT INTO email_confirmations (id, user_id, token_hash, expires_at)
VALUES ($1, $2, $3, $4);

-- name: GetConfirmationPasswordHash :one
SELECT users.password_hash FROM email_confirmations
JOIN users ON users.id = email_confirmations.user_id
WHERE email_confirmations.token_hash = sqlc.arg(token_hash) AND email_confirmations.expires_at > sqlc.arg(now);

-- name: ConfirmEmail :one
-- One statement, so that a failure never consumes the token without confirming the account.
-- Deleting the row is what makes a token usable once.
-- The user is locked first, in the order of a delete that cascades to the confirmation:
-- a registration replacing this account would otherwise deadlock with it.
WITH owner AS (
    SELECT users.id FROM users
    JOIN email_confirmations ON email_confirmations.user_id = users.id
    WHERE email_confirmations.token_hash = sqlc.arg(token_hash)
    FOR UPDATE OF users
), consumed AS (
    DELETE FROM email_confirmations
    WHERE token_hash = sqlc.arg(token_hash) AND expires_at > sqlc.arg(now)
      AND user_id = (SELECT id FROM owner)
    RETURNING user_id
)
UPDATE users
SET email_confirmed_at = COALESCE(users.email_confirmed_at, sqlc.arg(now)), updated_at = sqlc.arg(now)
FROM consumed
WHERE users.id = consumed.user_id
RETURNING users.id;
