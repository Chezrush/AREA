-- The outputs of the reactions, kept under their idempotency key so that a repeated call does not
-- act twice.

-- +goose Up
CREATE TABLE executions (
    id              uuid PRIMARY KEY,
    idempotency_key text        NOT NULL,
    user_id         uuid        NOT NULL,
    -- SHA-256 of the provider, the reaction and the params.
    request_hash    bytea       NOT NULL,
    -- Null while the call runs: the key is then held by lease_id until lease_until.
    outputs         jsonb,
    lease_id        uuid        NOT NULL,
    lease_until     timestamptz NOT NULL,
    expires_at      timestamptz NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT uq_executions_idempotency_key UNIQUE (idempotency_key),
    CONSTRAINT ck_executions_request_hash CHECK (octet_length(request_hash) = 32)
);

CREATE INDEX idx_executions_user_id ON executions (user_id);
CREATE INDEX idx_executions_expires_at ON executions (expires_at);

-- +goose Down
DROP TABLE executions;
