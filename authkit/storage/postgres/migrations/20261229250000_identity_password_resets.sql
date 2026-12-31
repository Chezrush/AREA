-- Password resets (#516): one live link per account, of which only the SHA-256 digest of the token
-- is stored. A used row stays until the next request replaces it.

-- +goose Up
ALTER TABLE users ADD COLUMN password_changed_at timestamptz;

CREATE TABLE password_resets (
    id         uuid PRIMARY KEY,
    user_id    uuid        NOT NULL CONSTRAINT uq_password_resets_user_id UNIQUE
                           CONSTRAINT fk_password_resets_user_id REFERENCES users (id) ON DELETE CASCADE,
    token_hash bytea       NOT NULL CONSTRAINT uq_password_resets_token_hash UNIQUE
                           CONSTRAINT ck_password_resets_token_hash CHECK (octet_length(token_hash) = 32),
    expires_at timestamptz NOT NULL,
    used_at    timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE outbox_events
    DROP CONSTRAINT ck_outbox_events_kind,
    ADD CONSTRAINT ck_outbox_events_kind CHECK (kind IN ('factor_reset', 'role_changed', 'factor_enabled', 'factor_disabled', 'passkey_added', 'passkey_removed', 'password_changed'));

-- +goose Down
-- The former constraint refuses these rows: their e-mails are dropped.
DELETE FROM outbox_events WHERE kind = 'password_changed';
ALTER TABLE outbox_events
    DROP CONSTRAINT ck_outbox_events_kind,
    ADD CONSTRAINT ck_outbox_events_kind CHECK (kind IN ('factor_reset', 'role_changed', 'factor_enabled', 'factor_disabled', 'passkey_added', 'passkey_removed'));
DROP TABLE password_resets;
ALTER TABLE users DROP COLUMN password_changed_at;
