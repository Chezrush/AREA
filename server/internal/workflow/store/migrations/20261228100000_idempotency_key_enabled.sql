-- Whether the workflow was created enabled. The request does not tell when it leaves the state out,
-- so the first answer cannot be rebuilt without it. The creations made by a released
-- version before this one were all enabled.

-- +goose Up
ALTER TABLE idempotency_keys ADD COLUMN enabled boolean NOT NULL DEFAULT true;

-- +goose Down
ALTER TABLE idempotency_keys DROP COLUMN enabled;
