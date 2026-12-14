-- Idempotency keys of workflow creations. A row outlives its workflow, so that repeating a
-- creation never creates it a second time. It holds no copy of the workflow: the first result is
-- rebuilt from the repeated request, which the digest proves to be the same.

-- +goose Up
CREATE TABLE idempotency_keys (
    id             uuid PRIMARY KEY,
    user_id        uuid        NOT NULL,
    key            text        NOT NULL,
    request_digest bytea       NOT NULL,
    -- No foreign key: the workflow may be deleted since.
    workflow_id    uuid        NOT NULL,
    version_id     uuid        NOT NULL,
    created_at     timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT uq_idempotency_keys_user_id_key UNIQUE (user_id, key),
    CONSTRAINT ck_idempotency_keys_key CHECK (char_length(key) BETWEEN 1 AND 255)
);

-- +goose Down
DROP TABLE idempotency_keys;
