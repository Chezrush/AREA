-- name: ClaimExecution :exec
-- Takes a free key, or the key of the same request whose holder let its lease expire. Otherwise it
-- changes nothing: GetExecution tells who holds the key.
INSERT INTO executions (id, idempotency_key, user_id, request_hash, lease_id, lease_until, expires_at, created_at)
VALUES (
    sqlc.arg(id), sqlc.arg(idempotency_key), sqlc.arg(user_id), sqlc.arg(request_hash), sqlc.arg(lease_id),
    sqlc.arg(lease_until), sqlc.arg(expires_at), sqlc.arg(now)
)
ON CONFLICT (idempotency_key) DO UPDATE
SET lease_id = excluded.lease_id, lease_until = excluded.lease_until, expires_at = excluded.expires_at
WHERE executions.outputs IS NULL AND executions.lease_until <= sqlc.arg(now)
    AND executions.user_id = excluded.user_id AND executions.request_hash = excluded.request_hash;

-- name: GetExecution :one
SELECT *
FROM executions
WHERE idempotency_key = sqlc.arg(idempotency_key);

-- name: CompleteExecution :exec
-- The first outputs stay: the effect happened even if another caller took the lease over meanwhile.
UPDATE executions
SET outputs = sqlc.arg(outputs), expires_at = sqlc.arg(expires_at)
WHERE idempotency_key = sqlc.arg(idempotency_key) AND user_id = sqlc.arg(user_id)
    AND request_hash = sqlc.arg(request_hash) AND outputs IS NULL;

-- name: ReleaseExecution :exec
-- After a failure, so that a retry does not wait for the lease to expire.
DELETE FROM executions
WHERE idempotency_key = sqlc.arg(idempotency_key) AND lease_id = sqlc.arg(lease_id) AND outputs IS NULL;

-- name: DeleteExpiredExecutions :exec
DELETE FROM executions
WHERE expires_at <= sqlc.arg(now);
