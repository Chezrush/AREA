-- Outbox of the identity events: a row is written in the transaction of the change it reports, and
-- marked once handled. It goes away with its account.

-- +goose Up
CREATE TABLE outbox_events (
    id          uuid PRIMARY KEY,
    kind        text        NOT NULL,
    dedup_key   text        NOT NULL,
    user_id     uuid        NOT NULL,
    data        jsonb       NOT NULL,
    occurred_at timestamptz NOT NULL,
    handled_at  timestamptz,
    CONSTRAINT fk_outbox_events_user_id FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT uq_outbox_events_kind_dedup_key UNIQUE (kind, dedup_key),
    CONSTRAINT ck_outbox_events_kind CHECK (kind IN ('factor_reset', 'role_changed'))
);

CREATE INDEX idx_outbox_events_user_id ON outbox_events (user_id);

-- +goose Down
DROP TABLE outbox_events;
