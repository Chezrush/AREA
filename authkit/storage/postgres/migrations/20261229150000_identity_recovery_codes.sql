-- Single-use recovery codes of the second factor (ADR 0027): only their SHA-256 digest.

-- +goose Up
CREATE TABLE recovery_codes (
    id         uuid PRIMARY KEY,
    user_id    uuid NOT NULL CONSTRAINT fk_recovery_codes_user_id REFERENCES users (id) ON DELETE CASCADE,
    code_hash  bytea NOT NULL CONSTRAINT uq_recovery_codes_code_hash UNIQUE,
    used_at    timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_recovery_codes_user_id ON recovery_codes (user_id);

-- +goose Down
DROP TABLE recovery_codes;
