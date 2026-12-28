-- When the user of a session last proved again who they are, which sensitive account actions ask
-- to be recent.

-- +goose Up
-- NULL: not since the session was opened, and its opening is then the time that counts. An existing
-- session is therefore judged on its real age.
ALTER TABLE sessions ADD COLUMN reauthenticated_at timestamptz;

-- +goose Down
ALTER TABLE sessions DROP COLUMN reauthenticated_at;
