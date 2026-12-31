-- name: LockFactors :one
-- Every change of the second factors of an account, and every use of a recovery code, takes this
-- lock first: two cannot interleave or deadlock. A new session updates the account (last login),
-- so it waits for this lock too; rows that only refer to the account do not.
SELECT id FROM users WHERE id = $1 FOR NO KEY UPDATE;

-- name: HasSecondFactor :one
-- A confirmed TOTP secret or a passkey, on any host.
SELECT EXISTS (SELECT 1 FROM totp_credentials t WHERE t.user_id = $1 AND t.confirmed_at IS NOT NULL)
    OR EXISTS (SELECT 1 FROM webauthn_credentials w WHERE w.user_id = $1);

-- name: DeleteOrphanRecoveryCodes :exec
-- Removes the recovery codes of an account that has no factor left. A pending TOTP secret is not one.
DELETE FROM recovery_codes r
WHERE r.user_id = $1
  AND NOT EXISTS (SELECT 1 FROM totp_credentials t WHERE t.user_id = $1 AND t.confirmed_at IS NOT NULL)
  AND NOT EXISTS (SELECT 1 FROM webauthn_credentials w WHERE w.user_id = $1);
