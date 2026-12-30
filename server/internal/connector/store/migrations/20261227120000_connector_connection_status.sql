-- Why and since when a connection has its status, for the screens that ask to connect again.

-- +goose Up
ALTER TABLE connections
    -- Set with needs_reauth only.
    ADD COLUMN status_reason     text,
    ADD COLUMN status_changed_at timestamptz,
    ADD CONSTRAINT ck_connections_status_reason CHECK (status_reason IN ('revoked', 'expired'));

-- Until now updated_at only moved with an authorization or with the loss of the access. No
-- provider so far gives a token that expires without a refresh token: a lost one was refused.
UPDATE connections
SET status_changed_at = updated_at,
    status_reason     = CASE WHEN status = 'needs_reauth' THEN 'revoked' END;

-- The default serves the replicas of the previous version during a deployment.
ALTER TABLE connections
    ALTER COLUMN status_changed_at SET DEFAULT now(),
    ALTER COLUMN status_changed_at SET NOT NULL;

-- +goose Down
ALTER TABLE connections
    DROP CONSTRAINT ck_connections_status_reason,
    DROP COLUMN status_reason,
    DROP COLUMN status_changed_at;
