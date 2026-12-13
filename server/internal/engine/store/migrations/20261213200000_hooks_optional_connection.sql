-- A hook may have no connection: connector then uses the user's connection to
-- the provider, or none for a provider without authentication.

-- +goose Up
ALTER TABLE hooks ALTER COLUMN connection_id DROP NOT NULL;

-- +goose Down
-- Fails while a hook has no connection, rather than deleting it.
ALTER TABLE hooks ALTER COLUMN connection_id SET NOT NULL;
