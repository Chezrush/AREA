-- Aggregate view of the workflows for the metrics and the dashboards (SYS-OBS). No identifier and
-- no name in it.

-- +goose Up
CREATE VIEW stats_workflows_total AS
SELECT count(*) AS total,
       count(*) FILTER (WHERE enabled) AS enabled
FROM workflows;

-- The grafana role reads this view and no table. db-init creates it; a database without it
-- (tests) has nothing to grant.
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT FROM pg_roles WHERE rolname = 'grafana') THEN
        EXECUTE format('GRANT USAGE ON SCHEMA %I TO grafana', current_schema());
        GRANT SELECT ON stats_workflows_total TO grafana;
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
DROP VIEW stats_workflows_total;
