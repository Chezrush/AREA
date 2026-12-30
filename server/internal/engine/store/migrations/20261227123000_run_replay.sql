-- Replaying a failed run (#342): a new run on the same event, which starts at the failed node with the
-- results of the steps before it. The original never changes; its dead letter names the replay.

-- +goose Up
ALTER TABLE runs
    ADD COLUMN replay_of uuid,
    -- The original at the start of a chain of replays: the idempotency keys of its reactions go on.
    ADD COLUMN first_run_id uuid,
    ADD CONSTRAINT fk_runs_replay_of FOREIGN KEY (replay_of) REFERENCES runs (id),
    ADD CONSTRAINT fk_runs_first_run_id FOREIGN KEY (first_run_id) REFERENCES runs (id),
    ADD CONSTRAINT ck_runs_replay CHECK ((replay_of IS NULL) = (first_run_id IS NULL));

-- An event still starts one run only; its replays share it.
ALTER TABLE runs DROP CONSTRAINT uq_runs_hook_event_id;
CREATE UNIQUE INDEX uq_runs_hook_event_id ON runs (hook_event_id) WHERE replay_of IS NULL;

ALTER TABLE run_steps ADD COLUMN reused boolean NOT NULL DEFAULT false;

ALTER TABLE dead_letters
    ADD COLUMN replay_run_id uuid,
    ADD COLUMN replayed_at timestamptz,
    -- Idempotency-Key of the request that replayed it.
    ADD COLUMN replay_key text,
    ADD CONSTRAINT fk_dead_letters_replay_run_id FOREIGN KEY (replay_run_id) REFERENCES runs (id),
    ADD CONSTRAINT ck_dead_letters_replay CHECK (
        (replay_run_id IS NULL) = (replayed_at IS NULL) AND (replay_key IS NULL OR replay_run_id IS NOT NULL));

-- +goose Down
ALTER TABLE dead_letters DROP COLUMN replay_run_id, DROP COLUMN replayed_at, DROP COLUMN replay_key;
-- The replays go: before this migration an event has one run. They are finished runs, which only
-- lifting the triggers can remove.
ALTER TABLE runs DISABLE TRIGGER trg_runs_refuse_finished_change;
ALTER TABLE run_steps DISABLE TRIGGER trg_run_steps_refuse_finished_run;
ALTER TABLE run_step_attempts DISABLE TRIGGER trg_run_step_attempts_refuse_finished_run;
DELETE FROM runs WHERE replay_of IS NOT NULL;
ALTER TABLE run_step_attempts ENABLE TRIGGER trg_run_step_attempts_refuse_finished_run;
ALTER TABLE run_steps ENABLE TRIGGER trg_run_steps_refuse_finished_run;
ALTER TABLE runs ENABLE TRIGGER trg_runs_refuse_finished_change;
ALTER TABLE run_steps DROP COLUMN reused;
DROP INDEX uq_runs_hook_event_id;
ALTER TABLE runs
    DROP COLUMN replay_of,
    DROP COLUMN first_run_id,
    ADD CONSTRAINT uq_runs_hook_event_id UNIQUE (hook_event_id);
