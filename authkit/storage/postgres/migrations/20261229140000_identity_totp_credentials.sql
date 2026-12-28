-- TOTP secrets, sealed by the server (ADR 0027): at most one per account.

-- +goose Up
CREATE TABLE totp_credentials (
    user_id        uuid PRIMARY KEY CONSTRAINT fk_totp_credentials_user_id REFERENCES users (id) ON DELETE CASCADE,
    secret_sealed  bytea NOT NULL,
    key_id         text NOT NULL,
    -- Null while the enrolment is pending.
    confirmed_at   timestamptz,
    -- The last 30 s time step whose code was accepted: it and the earlier ones are refused.
    last_used_step bigint NOT NULL DEFAULT 0,
    created_at     timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE totp_credentials;
