-- What is known of the registration that created an account: its idempotency key,
-- if any, and when its confirmation email was sent. Both live on the account, so
-- they are removed with it. No digest of the password is kept for the key.

-- +goose Up
ALTER TABLE users
    ADD COLUMN registration_key          text,
    ADD COLUMN registration_completed_at timestamptz;

-- +goose Down
ALTER TABLE users
    DROP COLUMN registration_completed_at,
    DROP COLUMN registration_key;
