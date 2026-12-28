-- name: CreateRecoveryCode :exec
INSERT INTO recovery_codes (id, user_id, code_hash, created_at)
VALUES (sqlc.arg(id), sqlc.arg(user_id), sqlc.arg(code_hash), sqlc.arg(now));

-- name: DeleteRecoveryCodes :exec
DELETE FROM recovery_codes WHERE user_id = $1;

-- name: CountRecoveryCodes :one
SELECT count(*) FROM recovery_codes WHERE user_id = $1 AND used_at IS NULL;

-- name: UseRecoveryCode :execrows
UPDATE recovery_codes
SET used_at = sqlc.arg(now)
WHERE user_id = sqlc.arg(user_id) AND code_hash = sqlc.arg(code_hash) AND used_at IS NULL;
