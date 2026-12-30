-- Identity tables: accounts, pending email confirmations and sessions.
-- Names are unqualified: the identity role has search_path = identity.
-- Rows are hard deleted (contract § 9): removing a user removes its confirmations and sessions.

-- +goose Up
CREATE TABLE users (
    id                 uuid PRIMARY KEY,
    email              text        NOT NULL,
    password_hash      text        NOT NULL,
    email_confirmed_at timestamptz,
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now()
);

-- One account per address, whatever its case. The address is kept as the user typed it.
CREATE UNIQUE INDEX uq_users_email ON users (lower(email));

-- Only the SHA-256 hash of a token is stored: reading the database gives no usable token.
CREATE TABLE email_confirmations (
    id         uuid PRIMARY KEY,
    user_id    uuid        NOT NULL,
    token_hash bytea       NOT NULL,
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT fk_email_confirmations_user_id FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT uq_email_confirmations_token_hash UNIQUE (token_hash),
    CONSTRAINT ck_email_confirmations_token_hash CHECK (octet_length(token_hash) = 32)
);

CREATE INDEX idx_email_confirmations_user_id ON email_confirmations (user_id);

CREATE TABLE sessions (
    id         uuid PRIMARY KEY,
    user_id    uuid        NOT NULL,
    token_hash bytea       NOT NULL,
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT fk_sessions_user_id FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT uq_sessions_token_hash UNIQUE (token_hash),
    CONSTRAINT ck_sessions_token_hash CHECK (octet_length(token_hash) = 32)
);

CREATE INDEX idx_sessions_user_id ON sessions (user_id);

-- +goose Down
DROP TABLE sessions;
DROP TABLE email_confirmations;
DROP TABLE users;
