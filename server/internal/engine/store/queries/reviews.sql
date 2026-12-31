-- name: OpenReview :exec
INSERT INTO reviews (id, run_id, user_id, node_id, value, on_timeout, expires_at, created_at)
SELECT @id, runs.id, runs.user_id, @node_id, @value, @on_timeout, @expires_at, @now
FROM runs
WHERE runs.id = @run_id;

-- name: SuspendRun :exec
UPDATE runs
SET status = 'suspended', started_at = COALESCE(started_at, @now), next_retry_at = NULL
WHERE id = @id AND status IN ('queued', 'running', 'retrying');
