-- Events of a passkey added or removed by its user.

-- +goose Up
ALTER TABLE outbox_events
    DROP CONSTRAINT ck_outbox_events_kind,
    ADD CONSTRAINT ck_outbox_events_kind CHECK (kind IN ('factor_reset', 'role_changed', 'factor_enabled', 'factor_disabled', 'passkey_added', 'passkey_removed'));

-- +goose Down
-- The former constraint refuses these rows: their e-mails are dropped.
DELETE FROM outbox_events WHERE kind IN ('passkey_added', 'passkey_removed');
ALTER TABLE outbox_events
    DROP CONSTRAINT ck_outbox_events_kind,
    ADD CONSTRAINT ck_outbox_events_kind CHECK (kind IN ('factor_reset', 'role_changed', 'factor_enabled', 'factor_disabled'));
