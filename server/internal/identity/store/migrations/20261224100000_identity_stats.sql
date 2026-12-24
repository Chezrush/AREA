-- Aggregate views of the accounts for the metrics and the dashboards (SYS-OBS), and the time of
-- the last login that they count. No identifier and no address in any view.

-- +goose Up
-- Null for an account that has not logged in since this column exists.
ALTER TABLE users ADD COLUMN last_login_at timestamptz;

-- active_7d counts the accounts that logged in during the last 7 days, not those that only used
-- an older session.
CREATE VIEW stats_users_total AS
SELECT count(*) AS total,
       count(*) FILTER (WHERE last_login_at >= now() - interval '7 days') AS active_7d
FROM users;

-- A day is a UTC day. Accounts are hard deleted, so a removed one leaves its day.
CREATE VIEW stats_users_daily AS
SELECT (created_at AT TIME ZONE 'UTC')::date AS day,
       count(*) AS new_users
FROM users
GROUP BY 1;

-- The grafana role reads these views and no table. db-init creates it; a database without it
-- (tests) has nothing to grant.
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT FROM pg_roles WHERE rolname = 'grafana') THEN
        EXECUTE format('GRANT USAGE ON SCHEMA %I TO grafana', current_schema());
        GRANT SELECT ON stats_users_total, stats_users_daily TO grafana;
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
DROP VIEW stats_users_daily;
DROP VIEW stats_users_total;
ALTER TABLE users DROP COLUMN last_login_at;
