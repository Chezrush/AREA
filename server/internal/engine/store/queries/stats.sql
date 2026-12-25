-- name: ReadRunStats :many
-- One statement, so that the buckets of a status agree with its total.
SELECT t.status::text AS status,
       t.runs::bigint AS runs,
       t.duration_sum_seconds::double precision AS duration_sum_seconds,
       b.le::double precision AS le,
       b.runs::bigint AS bucket_runs
FROM stats_run_totals t
JOIN stats_run_duration_buckets b ON b.status = t.status
ORDER BY t.status, b.le;

-- name: ReadUserRunDays :many
-- The days of one user that have a run. A duration of -1 means that no run of the day finished.
SELECT (created_at AT TIME ZONE 'UTC')::date AS day,
       count(*) AS total,
       count(*) FILTER (WHERE status = 'succeeded') AS succeeded,
       count(*) FILTER (WHERE status = 'failed') AS failed,
       count(*) FILTER (WHERE status = 'rejected') AS rejected,
       count(*) FILTER (WHERE status = 'expired') AS expired,
       COALESCE(percentile_cont(0.5) WITHIN GROUP (ORDER BY
           CASE WHEN finished_at IS NOT NULL THEN GREATEST(EXTRACT(EPOCH FROM (finished_at - created_at)), 0) END
       ), -1)::double precision AS p50_seconds,
       COALESCE(percentile_cont(0.95) WITHIN GROUP (ORDER BY
           CASE WHEN finished_at IS NOT NULL THEN GREATEST(EXTRACT(EPOCH FROM (finished_at - created_at)), 0) END
       ), -1)::double precision AS p95_seconds,
       COALESCE(max(
           CASE WHEN finished_at IS NOT NULL THEN GREATEST(EXTRACT(EPOCH FROM (finished_at - created_at)), 0) END
       ), -1)::double precision AS longest_seconds
FROM runs
WHERE user_id = sqlc.arg(user_id)
  AND created_at >= sqlc.arg(created_from)::timestamptz
  AND created_at < sqlc.arg(created_before)::timestamptz
  AND (sqlc.narg(workflow_id)::uuid IS NULL OR workflow_id = sqlc.narg(workflow_id)::uuid)
GROUP BY 1
ORDER BY 1;

-- name: ReadUserFailingWorkflows :many
SELECT workflow_id,
       count(*) FILTER (WHERE status = 'failed') AS failed,
       count(*) FILTER (WHERE status IN ('succeeded', 'failed', 'rejected', 'expired')) AS finished
FROM runs
WHERE user_id = sqlc.arg(user_id)
  AND created_at >= sqlc.arg(created_from)::timestamptz
  AND created_at < sqlc.arg(created_before)::timestamptz
  AND (sqlc.narg(workflow_id)::uuid IS NULL OR workflow_id = sqlc.narg(workflow_id)::uuid)
GROUP BY workflow_id
HAVING count(*) FILTER (WHERE status = 'failed') > 0
ORDER BY failed DESC, workflow_id
LIMIT sqlc.arg(row_limit);
