-- name: CreateOAuthState :exec
INSERT INTO oauth_states (id, state_hash, user_id, provider_id, key_id, code_verifier, expires_at, return_url, code)
VALUES (
    sqlc.arg(id), sqlc.arg(state_hash), sqlc.arg(user_id), sqlc.arg(provider_id), sqlc.narg(key_id),
    sqlc.narg(code_verifier), sqlc.arg(expires_at), sqlc.narg(return_url), sqlc.narg(code)
);

-- name: ConsumeOAuthState :one
-- Deleting is what makes a state single use, even for two callbacks at the same moment.
-- Scoped by user: the callback of someone else neither completes nor cancels a flow. A flow of the
-- app never ends here.
DELETE FROM oauth_states
WHERE state_hash = sqlc.arg(state_hash) AND user_id = sqlc.arg(user_id) AND expires_at > sqlc.arg(now)
    AND return_url IS NULL
RETURNING id, user_id, provider_id, key_id, code_verifier;

-- name: DeleteExpiredOAuthStates :exec
DELETE FROM oauth_states
WHERE expires_at <= sqlc.arg(now);

-- name: TakeAppState :one
-- Not scoped by user: the browser of the app has no session.
DELETE FROM oauth_states
WHERE state_hash = sqlc.arg(state_hash) AND expires_at > sqlc.arg(now) AND return_url IS NOT NULL AND code IS NULL
RETURNING id, user_id, provider_id, key_id, code_verifier, return_url;

-- name: ConsumeAppTicket :one
DELETE FROM oauth_states
WHERE state_hash = sqlc.arg(state_hash) AND user_id = sqlc.arg(user_id) AND expires_at > sqlc.arg(now)
    AND code IS NOT NULL
RETURNING id, user_id, provider_id, key_id, code_verifier, code;
