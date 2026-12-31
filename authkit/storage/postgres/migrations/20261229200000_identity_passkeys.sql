-- Passkeys (WebAuthn, ADR 0027): the credentials of the accounts and the pending ceremonies.

-- +goose Up
-- The user handle that authenticators keep: random bytes, so that it says nothing about the account.
ALTER TABLE users ADD COLUMN webauthn_handle bytea CONSTRAINT uq_users_webauthn_handle UNIQUE;

CREATE TABLE webauthn_credentials (
    id               uuid PRIMARY KEY,
    user_id          uuid NOT NULL CONSTRAINT fk_webauthn_credentials_user_id REFERENCES users (id) ON DELETE CASCADE,
    -- The host the passkey works on: each one sees only its own.
    rp_id            text NOT NULL,
    credential_id    bytea NOT NULL CONSTRAINT uq_webauthn_credentials_credential_id UNIQUE,
    public_key       bytea NOT NULL,
    sign_count       bigint NOT NULL,
    transports       text[] NOT NULL,
    aaguid           uuid NOT NULL,
    attestation_type text NOT NULL,
    backup_eligible  boolean NOT NULL,
    backup_state     boolean NOT NULL,
    name             text NOT NULL,
    created_at       timestamptz NOT NULL DEFAULT now(),
    last_used_at     timestamptz
);
CREATE INDEX idx_webauthn_credentials_user_id ON webauthn_credentials (user_id);

-- At most one pending ceremony per account, host, kind and binding (session or sign-in challenge).
CREATE TABLE webauthn_ceremonies (
    user_id      uuid NOT NULL CONSTRAINT fk_webauthn_ceremonies_user_id REFERENCES users (id) ON DELETE CASCADE,
    rp_id        text NOT NULL,
    kind         text NOT NULL CONSTRAINT ck_webauthn_ceremonies_kind CHECK (kind IN ('registration', 'second_step', 'reauthentication')),
    binding_hash bytea NOT NULL,
    session_data bytea NOT NULL,
    expires_at   timestamptz NOT NULL,
    PRIMARY KEY (user_id, rp_id, kind, binding_hash)
);
CREATE INDEX idx_webauthn_ceremonies_expires_at ON webauthn_ceremonies (expires_at);

-- +goose Down
DROP TABLE webauthn_ceremonies;
DROP TABLE webauthn_credentials;
ALTER TABLE users DROP COLUMN webauthn_handle;
