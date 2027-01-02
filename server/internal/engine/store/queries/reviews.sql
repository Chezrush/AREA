-- name: OpenReview :exec
INSERT INTO reviews (id, run_id, user_id, node_id, next_node_id, value, on_timeout, expires_at, created_at)
SELECT @id, runs.id, runs.user_id, @node_id, @next_node_id, @value, @on_timeout, @expires_at, @now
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
       v.created_at, v.expires_at, v.decided_at, v.timed_out,
       left(v.value, sqlc.arg(max_length)::int)::text AS value,
       left(COALESCE(v.edited_value, ''), sqlc.arg(max_length)::int)::text AS edited_value,
       (GREATEST(char_length(v.value), char_length(v.edited_value)) > sqlc.arg(max_length)::int)::boolean AS value_truncated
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
       v.created_at, v.expires_at, v.decided_at, v.timed_out,
       left(v.value, sqlc.arg(max_length)::int)::text AS value,
       left(COALESCE(v.edited_value, ''), sqlc.arg(max_length)::int)::text AS edited_value,
       (GREATEST(char_length(v.value), char_length(v.edited_value)) > sqlc.arg(max_length)::int)::boolean AS value_truncated
FROM reviews v
JOIN runs r ON r.id = v.run_id
WHERE v.user_id = sqlc.arg(user_id) AND v.status <> 'pending'
  AND (sqlc.narg(after_at)::timestamptz IS NULL
       OR (v.decided_at, v.id) < (sqlc.narg(after_at)::timestamptz, sqlc.narg(after_id)::uuid))
ORDER BY v.decided_at DESC, v.id DESC
LIMIT sqlc.arg(row_limit);

-- name: GetReview :one
SELECT v.id, v.run_id, r.workflow_id, r.workflow_version_id, v.node_id, v.status, v.on_timeout,
       v.created_at, v.expires_at, v.decided_at, v.timed_out, v.value,
       COALESCE(v.edited_value, '')::text AS edited_value, false AS value_truncated
FROM reviews v
JOIN runs r ON r.id = v.run_id
WHERE v.id = $1 AND v.user_id = $2;

-- name: FindReviewRun :one
SELECT run_id
FROM reviews
WHERE id = $1 AND user_id = $2;

-- name: DueReviews :many
-- The reviews past their deadline. Nothing is locked: each is read again once its run is.
SELECT id, user_id
FROM reviews
WHERE status = 'pending' AND expires_at <= @now
ORDER BY expires_at
LIMIT @batch;

-- name: GetReviewToDecide :one
-- Read once its run is locked, so that two answers go one after the other.
SELECT status, node_id, next_node_id, value, on_timeout, expires_at
FROM reviews
WHERE id = $1;

-- name: DecideReview :exec
UPDATE reviews
SET status = @status, decided_at = @now, edited_value = sqlc.narg(edited_value), timed_out = @timed_out
WHERE id = @id;

-- name: FinishReviewStep :execrows
UPDATE run_steps
SET status = 'succeeded', outputs = @outputs, finished_at = @now
WHERE run_id = @run_id AND node_id = @node_id AND status = 'running';

-- name: ResumeRun :execrows
UPDATE runs
SET status = 'running'
WHERE id = $1 AND status = 'suspended';
