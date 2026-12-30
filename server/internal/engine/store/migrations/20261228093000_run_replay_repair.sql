-- Repairs of the dead letter store (#341) and of the replays (#342).

-- +goose Up
-- Checked at commit: the runs of a user go in any order, provided that they all go.
ALTER TABLE runs
    ALTER CONSTRAINT fk_runs_replay_of DEFERRABLE INITIALLY DEFERRED,
    ALTER CONSTRAINT fk_runs_first_run_id DEFERRABLE INITIALLY DEFERRED;
ALTER TABLE dead_letters ALTER CONSTRAINT fk_dead_letters_replay_run_id DEFERRABLE INITIALLY DEFERRED;

-- A run has one replay. The two other indexes serve the checks of a deletion.
CREATE UNIQUE INDEX uq_runs_replay_of ON runs (replay_of) WHERE replay_of IS NOT NULL;
CREATE INDEX idx_runs_first_run_id ON runs (first_run_id) WHERE first_run_id IS NOT NULL;
CREATE INDEX idx_dead_letters_replay_run_id ON dead_letters (replay_run_id) WHERE replay_run_id IS NOT NULL;

-- The runs that an earlier worker failed after the table existed: it does not write to it. A run that
-- still lacks its dead letter gets it when it is replayed.
INSERT INTO dead_letters (id, run_id, user_id, node_id, created_at)
SELECT gen_random_uuid(), r.id, r.user_id, s.node_id, r.finished_at
FROM runs r
JOIN run_steps s ON s.run_id = r.id AND s.status = 'failed'
WHERE r.status = 'failed' AND r.finished_at IS NOT NULL
ON CONFLICT ON CONSTRAINT uq_dead_letters_run_id DO NOTHING;

-- +goose Down
DROP INDEX idx_dead_letters_replay_run_id;
DROP INDEX idx_runs_first_run_id;
DROP INDEX uq_runs_replay_of;
ALTER TABLE dead_letters ALTER CONSTRAINT fk_dead_letters_replay_run_id NOT DEFERRABLE;
ALTER TABLE runs
    ALTER CONSTRAINT fk_runs_first_run_id NOT DEFERRABLE,
    ALTER CONSTRAINT fk_runs_replay_of NOT DEFERRABLE;
