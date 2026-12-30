-- When the next attempt of a retrying run is due, for the history of its user.

-- +goose Up
-- Null unless the run is retrying, and for a run that was already retrying before this column.
ALTER TABLE runs ADD COLUMN next_retry_at timestamptz;

-- +goose Down
ALTER TABLE runs DROP COLUMN next_retry_at;
