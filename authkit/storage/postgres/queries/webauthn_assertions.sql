-- name: UsePasskey :execrows
-- The counter must go up, unless the authenticator has none (0 on both sides).
UPDATE webauthn_credentials
SET sign_count = sqlc.arg(sign_count), backup_state = sqlc.arg(backup_state), last_used_at = sqlc.arg(now)
WHERE id = sqlc.arg(id) AND (sign_count < sqlc.arg(sign_count) OR (sign_count = 0 AND sqlc.arg(sign_count) = 0));

-- name: PasskeyExists :one
SELECT EXISTS (SELECT 1 FROM webauthn_credentials WHERE id = sqlc.arg(id));
