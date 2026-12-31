-- With sliding sessions, somebody who uses the product every day signs in once in 90 days: an
-- account is also active when one of its sessions was used.

-- +goose Up
CREATE OR REPLACE VIEW stats_users_total AS
SELECT count(*) AS total,
       count(*) FILTER (
           WHERE last_login_at >= now() - interval '7 days'
              OR EXISTS (SELECT 1 FROM sessions s
                         WHERE s.user_id = users.id AND s.last_used_at >= now() - interval '7 days')
       ) AS active_7d
FROM users;

-- +goose Down
CREATE OR REPLACE VIEW stats_users_total AS
SELECT count(*) AS total,
       count(*) FILTER (WHERE last_login_at >= now() - interval '7 days') AS active_7d
FROM users;
