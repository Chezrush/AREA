-- The human reviews (#345): a run that reaches a review node waits here for its answer, and holds no
-- job and no worker meanwhile (ADR 0029).

-- +goose Up
CREATE TABLE reviews (
    id         uuid PRIMARY KEY,
    run_id     uuid        NOT NULL,
    user_id    uuid        NOT NULL,
    node_id    text        NOT NULL,
    status     text        NOT NULL DEFAULT 'pending',
    -- What the next nodes receive if it is approved as it is.
    value      text        NOT NULL,
    -- Copied from the node: what happens at expires_at without an answer.
    on_timeout text        NOT NULL,
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL,
    CONSTRAINT fk_reviews_run_id_node_id FOREIGN KEY (run_id, node_id)
        REFERENCES run_steps (run_id, node_id) ON DELETE CASCADE,
    CONSTRAINT uq_reviews_run_id_node_id UNIQUE (run_id, node_id),
    CONSTRAINT ck_reviews_status CHECK (status IN ('pending', 'approved', 'rejected', 'expired')),
    CONSTRAINT ck_reviews_on_timeout CHECK (on_timeout IN ('expired', 'rejected', 'approved'))
);

-- Who let a value through is part of the record of a run: it is written before the run finishes.
CREATE TRIGGER trg_reviews_refuse_finished_run
    BEFORE INSERT OR UPDATE OR DELETE ON reviews
    FOR EACH ROW EXECUTE FUNCTION refuse_finished_run_step_change();

-- +goose Down
DROP TABLE reviews;
