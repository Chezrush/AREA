-- Events of a second factor enabled or removed by its user.

-- +goose Up
ALTER TABLE outbox_events
    DROP CONSTRAINT ck_outbox_events_kind,
    ADD CONSTRAINT ck_outbox_events_kind CHECK (kind IN ('factor_reset', 'role_changed', 'factor_enabled', 'factor_disabled'));

-- +goose Down
-- The former constraint refuses these rows: their e-mails are dropped.
DELETE FROM outbox_events WHERE kind IN ('factor_enabled', 'factor_disabled');
ALTER TABLE outbox_events
    DROP CONSTRAINT ck_outbox_events_kind,
    ADD CONSTRAINT ck_outbox_events_kind CHECK (kind IN ('factor_reset', 'role_changed'));
