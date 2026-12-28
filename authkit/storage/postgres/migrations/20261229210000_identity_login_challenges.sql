-- Login challenges: what a right password opens when the account has a second factor (ADR 0027).
-- Only the SHA-256 digest of the token is stored.

-- +goose Up
CREATE TABLE login_challenges (
    id         uuid PRIMARY KEY,
    token_hash bytea NOT NULL CONSTRAINT uq_login_challenges_token_hash UNIQUE,
    user_id    uuid NOT NULL CONSTRAINT fk_login_challenges_user_id REFERENCES users (id) ON DELETE CASCADE,
    attempts   smallint NOT NULL DEFAULT 0,
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_login_challenges_user_id ON login_challenges (user_id);

-- +goose Down
DROP TABLE login_challenges;
