-- Aggregate view of the connections for the metrics and the dashboards (SYS-OBS). No identifier
-- and no account name in it.

-- +goose Up
-- needs_reauth is a connection to make again. It is recorded when a use of its token finds it
-- lost, not as soon as the provider revokes it. A provider with a connection has a row for both
-- statuses, so that a share exists before the first loss.
CREATE VIEW stats_connections AS
SELECT p.provider_id,
       s.status,
       count(c.id) AS connections
FROM (SELECT DISTINCT provider_id FROM connections) AS p
CROSS JOIN unnest(ARRAY['connected', 'needs_reauth']) AS s(status)
LEFT JOIN connections c ON c.provider_id = p.provider_id AND c.status = s.status
GROUP BY p.provider_id, s.status;

-- The grafana role reads this view and no table. db-init creates it; a database without it
-- (tests) has nothing to grant.
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT FROM pg_roles WHERE rolname = 'grafana') THEN
        EXECUTE format('GRANT USAGE ON SCHEMA %I TO grafana', current_schema());
        GRANT SELECT ON stats_connections TO grafana;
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
DROP VIEW stats_connections;
