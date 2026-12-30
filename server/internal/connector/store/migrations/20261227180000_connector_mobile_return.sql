-- An authorization started by the mobile app comes back to the app before it is finished.

-- +goose Up
ALTER TABLE oauth_states
    -- The link of the app; null for the web client.
    ADD COLUMN return_url text,
    -- What the provider gave, sealed, while the app has not finished; state_hash is then the ticket's.
    ADD COLUMN code       bytea,
    DROP CONSTRAINT ck_oauth_states_code_verifier,
    ADD CONSTRAINT ck_oauth_states_key_id CHECK ((code_verifier IS NULL AND code IS NULL) = (key_id IS NULL)),
    ADD CONSTRAINT ck_oauth_states_code CHECK (code IS NULL OR return_url IS NOT NULL);

-- +goose Down
-- Without the link, a flow of the app would pass for one of the web client.
DELETE FROM oauth_states WHERE return_url IS NOT NULL;
ALTER TABLE oauth_states
    DROP CONSTRAINT ck_oauth_states_code,
    DROP CONSTRAINT ck_oauth_states_key_id,
    ADD CONSTRAINT ck_oauth_states_code_verifier CHECK ((code_verifier IS NULL) = (key_id IS NULL)),
    DROP COLUMN code,
    DROP COLUMN return_url;
