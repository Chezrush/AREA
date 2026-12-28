-- The language of an account, taken at its registration: its e-mails are written in it. No constraint
-- lists the languages, so that adding one needs no migration: the server holds the list.

-- +goose Up
ALTER TABLE users ADD COLUMN locale text NOT NULL DEFAULT 'en';

-- +goose Down
ALTER TABLE users DROP COLUMN locale;
