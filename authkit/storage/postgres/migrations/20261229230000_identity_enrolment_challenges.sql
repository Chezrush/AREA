-- Enrollment challenges: what a right password opens for a member of the staff who has no TOTP yet
-- (ADR 0027). Only digests of the token and of the e-mail code are stored.

-- +goose Up
CREATE TABLE enrolment_challenges (
    user_id        uuid PRIMARY KEY CONSTRAINT fk_enrolment_challenges_user_id REFERENCES users (id) ON DELETE CASCADE,
    token_hash     bytea NOT NULL CONSTRAINT uq_enrolment_challenges_token_hash UNIQUE,
    code_hash      bytea NOT NULL,
    -- Null until the e-mail code is accepted.
    verified_at    timestamptz,
    -- The attempts on the codes since attempts_since, over the challenges of the account.
    attempts       smallint NOT NULL DEFAULT 0,
    attempts_since timestamptz NOT NULL,
    -- The codes sent since sends_since.
    sends          smallint NOT NULL DEFAULT 1,
    sends_since    timestamptz NOT NULL,
    expires_at     timestamptz NOT NULL,
    -- When the last code was sent.
    created_at     timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE enrolment_challenges;
