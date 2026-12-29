-- name: SavePasswordReset :execrows
-- A new request replaces the reset of the account, live or used. A member of the staff without
-- TOTP has none: the link and the e-mail code of the enrollment would give the account to whoever
-- reads the mailbox. The same condition refuses a link issued before the account became one.
INSERT INTO password_resets (id, user_id, token_hash, expires_at, created_at)
SELECT sqlc.arg(id)::uuid, users.id, sqlc.arg(token_hash)::bytea, sqlc.arg(expires_at)::timestamptz, sqlc.arg(now)::timestamptz
FROM users
WHERE users.id = sqlc.arg(user_id)
  AND NOT EXISTS (
      SELECT 1 FROM staff_roles WHERE staff_roles.user_id = users.id
      AND NOT EXISTS (SELECT 1 FROM totp_credentials t WHERE t.user_id = users.id AND t.confirmed_at IS NOT NULL))
ON CONFLICT (user_id) DO UPDATE
SET id = EXCLUDED.id, token_hash = EXCLUDED.token_hash, expires_at = EXCLUDED.expires_at,
    created_at = EXCLUDED.created_at, used_at = NULL;

-- name: GetPasswordResetUser :one
SELECT users.id, users.email, users.email_confirmed_at, users.created_at FROM password_resets
JOIN users ON users.id = password_resets.user_id
WHERE password_resets.token_hash = sqlc.arg(token_hash)
  AND password_resets.used_at IS NULL AND password_resets.expires_at > sqlc.arg(now)
  AND NOT EXISTS (
      SELECT 1 FROM staff_roles WHERE staff_roles.user_id = users.id
      AND NOT EXISTS (SELECT 1 FROM totp_credentials t WHERE t.user_id = users.id AND t.confirmed_at IS NOT NULL));

-- name: LockPasswordResetUser :one
-- FOR UPDATE, stronger than the lock of a new session: it also holds back the rows that only refer
-- to the account, such as a login challenge, until the reset is committed.
SELECT users.id FROM users
JOIN password_resets ON password_resets.user_id = users.id
WHERE password_resets.token_hash = sqlc.arg(token_hash)
FOR UPDATE OF users;

-- name: UsePasswordReset :one
UPDATE password_resets SET used_at = sqlc.arg(now)::timestamptz
WHERE password_resets.token_hash = sqlc.arg(token_hash) AND password_resets.user_id = sqlc.arg(user_id)
  AND used_at IS NULL AND expires_at > sqlc.arg(now)::timestamptz
  AND NOT EXISTS (
      SELECT 1 FROM staff_roles WHERE staff_roles.user_id = password_resets.user_id
      AND NOT EXISTS (SELECT 1 FROM totp_credentials t WHERE t.user_id = password_resets.user_id AND t.confirmed_at IS NOT NULL))
RETURNING id;

-- name: SetPassword :one
UPDATE users
SET password_hash = sqlc.arg(password_hash), password_changed_at = sqlc.arg(now)::timestamptz,
    updated_at = sqlc.arg(now)::timestamptz
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: DeleteUserLoginChallenges :exec
DELETE FROM login_challenges WHERE user_id = $1;

-- name: DeleteUserWebAuthnCeremonies :exec
DELETE FROM webauthn_ceremonies WHERE user_id = $1;

-- name: DeletePendingTOTP :exec
-- An enrolment started and not confirmed. A confirmed factor is never touched.
DELETE FROM totp_credentials WHERE user_id = $1 AND confirmed_at IS NULL;
