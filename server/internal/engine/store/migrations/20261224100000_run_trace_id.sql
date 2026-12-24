-- The trace of a run (SYS-OBS): every span and log line of a run can be found from its record.

-- +goose Up
-- Null for runs recorded before this column: finished runs are never rewritten.
ALTER TABLE runs ADD COLUMN trace_id text;

-- A column added at the end keeps the view, and therefore its grant.
CREATE OR REPLACE VIEW stats_run_history AS
SELECT id AS run_id,
       created_at,
       finished_at,
       status,
       EXTRACT(EPOCH FROM (finished_at - created_at))::double precision AS duration_seconds,
       error_code,
       trigger_provider_id,
       trace_id
FROM runs;

-- +goose Down
-- A view cannot lose a column in place: it is made again, with its grant.
DROP VIEW stats_run_history;
CREATE VIEW stats_run_history AS
SELECT id AS run_id,
       created_at,
       finished_at,
       status,
       EXTRACT(EPOCH FROM (finished_at - created_at))::double precision AS duration_seconds,
       error_code,
       trigger_provider_id
FROM runs;
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT FROM pg_roles WHERE rolname = 'grafana') THEN
        GRANT SELECT ON stats_run_history TO grafana;
    END IF;
END;
$$;
-- +goose StatementEnd
ALTER TABLE runs DROP COLUMN trace_id;
