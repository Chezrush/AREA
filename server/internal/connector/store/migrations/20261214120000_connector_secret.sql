-- A secret of a connection that is not a token, such as a webhook URL, sealed like the tokens.

-- +goose Up
-- Null for a provider that keeps none.
ALTER TABLE connection_tokens ADD COLUMN secret bytea;

-- +goose Down
ALTER TABLE connection_tokens DROP COLUMN secret;
