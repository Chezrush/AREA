-- name: OpenReview :exec
INSERT INTO reviews (id, run_id, user_id, node_id, value, on_timeout, expires_at, created_at)
SELECT @id, runs.id, runs.user_id, @node_id, @value, @on_timeout, @expires_at, @now
FROM runs
WHERE runs.id = @run_id;

-- name: SuspendRun :exec
UPDATE runs
SET status = 'suspended', started_at = COALESCE(started_at, @now), next_retry_at = NULL
WHERE id = @id AND status IN ('queued', 'running', 'retrying');

-- name: ListPendingReviews :many
-- Keyset pagination on (expires_at, id), the first deadline first. The value is cut: a page of whole
-- ones could exceed the gRPC message limit.
SELECT v.id, v.run_id, r.workflow_id, r.workflow_version_id, v.node_id, v.status, v.on_timeout,
       v.created_at, v.expires_at, v.decided_at,
       left(v.value, sqlc.arg(max_length)::int)::text AS value,
       (char_length(v.value) > sqlc.arg(max_length)::int)::boolean AS value_truncated
FROM reviews v
JOIN runs r ON r.id = v.run_id
WHERE v.user_id = sqlc.arg(user_id) AND v.status = 'pending'
  AND (sqlc.narg(after_at)::timestamptz IS NULL
       OR (v.expires_at, v.id) > (sqlc.narg(after_at)::timestamptz, sqlc.narg(after_id)::uuid))
ORDER BY v.expires_at, v.id
LIMIT sqlc.arg(row_limit);

-- name: ListDecidedReviews :many
-- As ListPendingReviews, on (decided_at, id), the latest decision first.
SELECT v.id, v.run_id, r.workflow_id, r.workflow_version_id, v.node_id, v.status, v.on_timeout,
       v.created_at, v.expires_at, v.decided_at,
       left(v.value, sqlc.arg(max_length)::int)::text AS value,
       (char_length(v.value) > sqlc.arg(max_length)::int)::boolean AS value_truncated
FROM reviews v
JOIN runs r ON r.id = v.run_id
WHERE v.user_id = sqlc.arg(user_id) AND v.status <> 'pending'
  AND (sqlc.narg(after_at)::timestamptz IS NULL
       OR (v.decided_at, v.id) < (sqlc.narg(after_at)::timestamptz, sqlc.narg(after_id)::uuid))
ORDER BY v.decided_at DESC, v.id DESC
LIMIT sqlc.arg(row_limit);

-- name: GetReview :one
SELECT v.id, v.run_id, r.workflow_id, r.workflow_version_id, v.node_id, v.status, v.on_timeout,
       v.created_at, v.expires_at, v.decided_at, v.value, false AS value_truncated
FROM reviews v
JOIN runs r ON r.id = v.run_id
WHERE v.id = $1 AND v.user_id = $2;
