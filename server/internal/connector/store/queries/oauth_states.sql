-- name: CreateOAuthState :exec
INSERT INTO oauth_states (id, state_hash, user_id, provider_id, key_id, code_verifier, expires_at)
VALUES (
    sqlc.arg(id), sqlc.arg(state_hash), sqlc.arg(user_id), sqlc.arg(provider_id), sqlc.narg(key_id),
    sqlc.narg(code_verifier), sqlc.arg(expires_at)
);

-- name: ConsumeOAuthState :one
-- Deleting is what makes a state single use, even for two callbacks at the same moment.
-- Scoped by user: the callback of someone else neither completes nor cancels a flow.
DELETE FROM oauth_states
WHERE state_hash = sqlc.arg(state_hash) AND user_id = sqlc.arg(user_id) AND expires_at > sqlc.arg(now)
RETURNING id, user_id, provider_id, key_id, code_verifier;

-- name: DeleteExpiredOAuthStates :exec
DELETE FROM oauth_states
WHERE expires_at <= sqlc.arg(now);
