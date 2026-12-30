-- What explains a run to its user (#481): the steps that did not run and why, every attempt of a
-- retried step, and what the provider answered to a failed one.

-- +goose Up
ALTER TABLE run_steps
    ADD COLUMN skipped_reason text,
    ADD COLUMN provider_status integer,
    ADD COLUMN provider_reason text,
    ADD COLUMN retry_after_seconds integer,
    ADD CONSTRAINT ck_run_steps_skipped_reason CHECK (skipped_reason IS NULL OR (
        status = 'skipped' AND skipped_reason IN ('previous_failed', 'branch_not_taken')));

-- Only for a step that was retried: the row of a step already describes its only attempt.
CREATE TABLE run_step_attempts (
    id         uuid PRIMARY KEY,
    run_id     uuid        NOT NULL,
    node_id    text        NOT NULL,
    attempt    integer     NOT NULL,
    error_code text,
    started_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT fk_run_step_attempts_run_id_node_id FOREIGN KEY (run_id, node_id)
        REFERENCES run_steps (run_id, node_id) ON DELETE CASCADE,
    CONSTRAINT uq_run_step_attempts_run_id_node_id_attempt UNIQUE (run_id, node_id, attempt),
    CONSTRAINT ck_run_step_attempts_attempt CHECK (attempt >= 1)
);

CREATE TRIGGER trg_run_step_attempts_refuse_finished_run
    BEFORE INSERT OR UPDATE OR DELETE ON run_step_attempts
    FOR EACH ROW EXECUTE FUNCTION refuse_finished_run_step_change();

-- +goose Down
DROP TABLE run_step_attempts;
ALTER TABLE run_steps
    DROP COLUMN skipped_reason,
    DROP COLUMN provider_status,
    DROP COLUMN provider_reason,
    DROP COLUMN retry_after_seconds;
