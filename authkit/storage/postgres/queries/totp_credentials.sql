-- name: GetTOTPCredential :one
SELECT * FROM totp_credentials WHERE user_id = $1;

-- name: SavePendingTOTP :execrows
-- A confirmed secret is left alone: no row changes.
INSERT INTO totp_credentials (user_id, secret_sealed, key_id, created_at)
VALUES (sqlc.arg(user_id), sqlc.arg(secret_sealed), sqlc.arg(key_id), sqlc.arg(now))
ON CONFLICT (user_id) DO UPDATE
SET secret_sealed = EXCLUDED.secret_sealed, key_id = EXCLUDED.key_id, created_at = EXCLUDED.created_at, last_used_step = 0
WHERE totp_credentials.confirmed_at IS NULL;

-- name: ReplaceTOTP :exec
-- Puts a pending secret in place of any other, for a recovery.
INSERT INTO totp_credentials (user_id, secret_sealed, key_id, created_at)
VALUES (sqlc.arg(user_id), sqlc.arg(secret_sealed), sqlc.arg(key_id), sqlc.arg(now))
ON CONFLICT (user_id) DO UPDATE
SET secret_sealed = EXCLUDED.secret_sealed, key_id = EXCLUDED.key_id, created_at = EXCLUDED.created_at,
    confirmed_at = NULL, last_used_step = 0;

-- name: ConfirmTOTP :execrows
UPDATE totp_credentials
SET confirmed_at = sqlc.arg(now), last_used_step = sqlc.arg(step)
WHERE user_id = sqlc.arg(user_id) AND secret_sealed = sqlc.arg(secret_sealed) AND confirmed_at IS NULL;

-- name: UseTOTPStep :execrows
UPDATE totp_credentials
SET last_used_step = sqlc.arg(step)
WHERE user_id = sqlc.arg(user_id) AND confirmed_at IS NOT NULL AND last_used_step < sqlc.arg(step);

-- name: LockTOTP :one
-- Every change of the codes and of the secret locks the secret first: two cannot deadlock.
SELECT user_id FROM totp_credentials WHERE user_id = $1 FOR UPDATE;

-- name: LockConfirmedTOTP :one
-- Serialises the changes of the recovery codes of an account.
SELECT user_id FROM totp_credentials WHERE user_id = $1 AND confirmed_at IS NOT NULL FOR UPDATE;

-- name: DeleteConfirmedTOTP :execrows
DELETE FROM totp_credentials WHERE user_id = $1 AND confirmed_at IS NOT NULL;
