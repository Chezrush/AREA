-- name: SetWebAuthnHandle :one
-- Keeps the handle of an account that already has one.
UPDATE users
SET webauthn_handle = COALESCE(webauthn_handle, sqlc.arg(handle)::bytea)
WHERE id = sqlc.arg(id)
RETURNING webauthn_handle;

-- name: DeleteExpiredWebAuthnCeremonies :exec
DELETE FROM webauthn_ceremonies WHERE expires_at <= sqlc.arg(now);

-- name: SaveWebAuthnCeremony :exec
INSERT INTO webauthn_ceremonies (user_id, rp_id, kind, binding_hash, session_data, expires_at)
VALUES (sqlc.arg(user_id), sqlc.arg(rp_id), sqlc.arg(kind), sqlc.arg(binding_hash), sqlc.arg(session_data), sqlc.arg(expires_at))
ON CONFLICT (user_id, rp_id, kind, binding_hash) DO UPDATE
SET session_data = EXCLUDED.session_data, expires_at = EXCLUDED.expires_at;

-- name: TakeWebAuthnCeremony :one
-- Removing the row is what makes a ceremony work once.
DELETE FROM webauthn_ceremonies
WHERE user_id = sqlc.arg(user_id) AND rp_id = sqlc.arg(rp_id) AND kind = sqlc.arg(kind)
  AND binding_hash = sqlc.arg(binding_hash) AND expires_at > sqlc.arg(now)
RETURNING session_data;

-- name: CreatePasskey :exec
INSERT INTO webauthn_credentials (id, user_id, rp_id, credential_id, public_key, sign_count, transports, aaguid,
    attestation_type, backup_eligible, backup_state, name, created_at)
VALUES (sqlc.arg(id), sqlc.arg(user_id), sqlc.arg(rp_id), sqlc.arg(credential_id), sqlc.arg(public_key), sqlc.arg(sign_count),
    sqlc.arg(transports), sqlc.arg(aaguid), sqlc.arg(attestation_type), sqlc.arg(backup_eligible), sqlc.arg(backup_state),
    sqlc.arg(name), sqlc.arg(now));

-- name: ListPasskeys :many
SELECT * FROM webauthn_credentials
WHERE user_id = sqlc.arg(user_id) AND rp_id = sqlc.arg(rp_id)
ORDER BY created_at, id;

-- name: RenamePasskey :execrows
UPDATE webauthn_credentials SET name = sqlc.arg(name)
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id) AND rp_id = sqlc.arg(rp_id);

-- name: DeletePasskey :execrows
DELETE FROM webauthn_credentials
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id) AND rp_id = sqlc.arg(rp_id);
