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
