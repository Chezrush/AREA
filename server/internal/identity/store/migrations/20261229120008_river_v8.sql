-- River migration 8 (job id autoincrement), River v0.51.2, generated from rivermigrate (ADR 0010), copied from engine.
-- Do not edit: a River upgrade adds new files.

-- +goose Up
-- +goose StatementBegin
-- No-op. Postgres sequences already prevent automatically generated job IDs
-- from being reused.
SELECT 1;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- No-op. Postgres sequences already prevent automatically generated job IDs
-- from being reused.
SELECT 1;
-- +goose StatementEnd
