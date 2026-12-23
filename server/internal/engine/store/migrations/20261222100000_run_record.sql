-- The record of a run (SYS-OBS): the steps of a finished run cannot change, each run and step keeps
-- its provider, and aggregate views serve the metrics and the dashboards from the same rows as the
-- history.

-- +goose Up
-- Null for runs and steps recorded before these columns: finished runs are never rewritten.
ALTER TABLE runs ADD COLUMN trigger_provider_id text;
ALTER TABLE run_steps ADD COLUMN provider_id text;

-- The runs are locked before they are read, so that a step cannot slip in while another
-- transaction is finishing its run. search_path is kept for callers that have another one.
-- +goose StatementBegin
CREATE FUNCTION refuse_finished_run_step_change() RETURNS trigger
LANGUAGE plpgsql SET search_path FROM CURRENT AS $$
DECLARE
    touched uuid[];
BEGIN
    IF TG_OP = 'INSERT' THEN
        touched := ARRAY[NEW.run_id];
    ELSIF TG_OP = 'DELETE' THEN
        touched := ARRAY[OLD.run_id];
    ELSE
        touched := ARRAY[OLD.run_id, NEW.run_id];
    END IF;
    PERFORM 1 FROM runs WHERE id = ANY (touched) FOR NO KEY UPDATE;
    IF EXISTS (SELECT 1 FROM runs WHERE id = ANY (touched)
               AND status IN ('succeeded', 'failed', 'rejected', 'expired')) THEN
        RAISE EXCEPTION 'steps of a finished run cannot change'
            USING ERRCODE = 'check_violation';
    END IF;
    RETURN COALESCE(NEW, OLD);
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER trg_run_steps_refuse_finished_run
    BEFORE INSERT OR UPDATE OR DELETE ON run_steps
    FOR EACH ROW EXECUTE FUNCTION refuse_finished_run_step_change();

-- No user identifier and no name in any view. A day is a UTC day, and a run belongs to the day
-- it was created. Every final status has its row, so that a rate exists before the first failure.
CREATE VIEW stats_run_totals AS
SELECT s.status,
       count(r.id) AS runs,
       COALESCE(sum(GREATEST(EXTRACT(EPOCH FROM (r.finished_at - r.created_at)), 0)), 0)::double precision
           AS duration_sum_seconds
FROM unnest(ARRAY['succeeded', 'failed', 'rejected', 'expired']) AS s(status)
LEFT JOIN runs r ON r.status = s.status
GROUP BY s.status;

-- Cumulative, as a Prometheus histogram wants. From a run of one fast reaction to one whose steps
-- were retried for minutes. The runs are read once, whatever the number of buckets.
CREATE VIEW stats_run_duration_buckets AS
WITH counted AS (
    SELECT status,
           ARRAY[
               count(*) FILTER (WHERE seconds <= 0.1),
               count(*) FILTER (WHERE seconds <= 0.5),
               count(*) FILTER (WHERE seconds <= 1),
               count(*) FILTER (WHERE seconds <= 2.5),
               count(*) FILTER (WHERE seconds <= 5),
               count(*) FILTER (WHERE seconds <= 10),
               count(*) FILTER (WHERE seconds <= 30),
               count(*) FILTER (WHERE seconds <= 60),
               count(*) FILTER (WHERE seconds <= 120),
               count(*) FILTER (WHERE seconds <= 300),
               count(*) FILTER (WHERE seconds <= 600),
               count(*) FILTER (WHERE seconds <= 1800),
               count(*) FILTER (WHERE seconds <= 3600)
           ] AS runs
    FROM (SELECT status, EXTRACT(EPOCH FROM (finished_at - created_at)) AS seconds FROM runs) AS r
    GROUP BY status
)
SELECT s.status,
       b.le,
       COALESCE(c.runs[b.position], 0) AS runs
FROM unnest(ARRAY['succeeded', 'failed', 'rejected', 'expired']) AS s(status)
CROSS JOIN unnest(ARRAY[0.1, 0.5, 1, 2.5, 5, 10, 30, 60, 120, 300, 600, 1800, 3600]::double precision[])
    WITH ORDINALITY AS b(le, position)
LEFT JOIN counted c ON c.status = s.status;

CREATE VIEW stats_runs_daily AS
SELECT (created_at AT TIME ZONE 'UTC')::date AS day,
       status,
       count(*) AS runs,
       percentile_cont(0.5) WITHIN GROUP (ORDER BY EXTRACT(EPOCH FROM (finished_at - created_at))) AS p50_seconds,
       percentile_cont(0.95) WITHIN GROUP (ORDER BY EXTRACT(EPOCH FROM (finished_at - created_at))) AS p95_seconds
FROM runs
GROUP BY 1, 2;

-- A workflow is named by the end of its identifier, its random part: names are user text.
CREATE VIEW stats_workflow_failures_daily AS
SELECT (created_at AT TIME ZONE 'UTC')::date AS day,
       right(workflow_id::text, 8) AS workflow_ref,
       count(*) FILTER (WHERE status IN ('succeeded', 'failed', 'rejected', 'expired')) AS finished,
       count(*) FILTER (WHERE status = 'failed') AS failed
FROM runs
GROUP BY 1, 2;

-- role tells the provider of a trigger (counted in runs) from that of a reaction (counted in steps).
CREATE VIEW stats_provider_daily AS
SELECT (created_at AT TIME ZONE 'UTC')::date AS day,
       COALESCE(trigger_provider_id, 'unknown') AS provider_id,
       'trigger' AS role,
       count(*) AS total,
       count(*) FILTER (WHERE status = 'failed') AS failed
FROM runs
GROUP BY 1, 2
UNION ALL
SELECT (r.created_at AT TIME ZONE 'UTC')::date,
       s.provider_id,
       'reaction',
       count(*),
       count(*) FILTER (WHERE s.status = 'failed')
FROM run_steps s
JOIN runs r ON r.id = s.run_id
WHERE s.provider_id IS NOT NULL
GROUP BY 1, 2;

-- One row per run, for the executions dashboard: identifiers of runs only.
CREATE VIEW stats_run_history AS
SELECT id AS run_id,
       created_at,
       finished_at,
       status,
       EXTRACT(EPOCH FROM (finished_at - created_at))::double precision AS duration_seconds,
       error_code,
       trigger_provider_id
FROM runs;

-- The grafana role reads these views and no table. db-init creates it; a database without it
-- (tests) has nothing to grant.
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT FROM pg_roles WHERE rolname = 'grafana') THEN
        EXECUTE format('GRANT USAGE ON SCHEMA %I TO grafana', current_schema());
        GRANT SELECT ON stats_run_totals, stats_run_duration_buckets, stats_runs_daily,
            stats_workflow_failures_daily, stats_provider_daily, stats_run_history TO grafana;
    END IF;
END;
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT FROM pg_roles WHERE rolname = 'grafana') THEN
        EXECUTE format('REVOKE USAGE ON SCHEMA %I FROM grafana', current_schema());
    END IF;
END;
$$;
-- +goose StatementEnd
DROP VIEW stats_run_history;
DROP VIEW stats_provider_daily;
DROP VIEW stats_workflow_failures_daily;
DROP VIEW stats_runs_daily;
DROP VIEW stats_run_duration_buckets;
DROP VIEW stats_run_totals;
DROP TRIGGER trg_run_steps_refuse_finished_run ON run_steps;
DROP FUNCTION refuse_finished_run_step_change();
ALTER TABLE run_steps DROP COLUMN provider_id;
ALTER TABLE runs DROP COLUMN trigger_provider_id;
