-- Connector tables: connections to third-party accounts, their tokens and pending OAuth flows.
-- Names are unqualified: the connector role has search_path = connector.
-- user_id has no foreign key: accounts live in the identity schema (contract § 1).
-- Secrets are sealed by platform/crypto: the database never holds one in clear.

-- +goose Up
CREATE TABLE connections (
    id            uuid PRIMARY KEY,
    user_id       uuid        NOT NULL,
    provider_id   text        NOT NULL,
    status        text        NOT NULL DEFAULT 'connected',
    -- Stable identifier of the third-party account: connecting another one changes it.
    account_id    text,
    account_label text,
    scopes        text[]      NOT NULL DEFAULT '{}',
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now(),
    -- A user has at most one connection per provider.
    CONSTRAINT uq_connections_user_id_provider_id UNIQUE (user_id, provider_id),
    CONSTRAINT ck_connections_status CHECK (status IN ('connected', 'needs_reauth'))
);

-- Apart from connections, so that listing them never reads a token.
CREATE TABLE connection_tokens (
    connection_id uuid PRIMARY KEY,
    key_id        text        NOT NULL,
    access_token  bytea       NOT NULL,
    refresh_token bytea,
    -- Null when the provider gives a token that does not expire.
    expires_at    timestamptz,
    updated_at    timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT fk_connection_tokens_connection_id FOREIGN KEY (connection_id) REFERENCES connections (id) ON DELETE CASCADE
);

-- An OAuth flow that was started and not finished. Only the SHA-256 hash of the state is stored.
CREATE TABLE oauth_states (
    id            uuid PRIMARY KEY,
    state_hash    bytea       NOT NULL,
    user_id       uuid        NOT NULL,
    provider_id   text        NOT NULL,
    -- The PKCE verifier, sealed; null for a provider without PKCE.
    key_id        text,
    code_verifier bytea,
    expires_at    timestamptz NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT uq_oauth_states_state_hash UNIQUE (state_hash),
    CONSTRAINT ck_oauth_states_state_hash CHECK (octet_length(state_hash) = 32),
    CONSTRAINT ck_oauth_states_code_verifier CHECK ((code_verifier IS NULL) = (key_id IS NULL))
);

CREATE INDEX idx_oauth_states_user_id ON oauth_states (user_id);

-- +goose Down
DROP TABLE oauth_states;
DROP TABLE connection_tokens;
DROP TABLE connections;
