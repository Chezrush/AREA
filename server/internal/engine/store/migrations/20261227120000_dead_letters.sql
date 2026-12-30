-- The dead letter store (#341): what a run could not do, kept until its user replays it. A finished
-- run is immutable, so what happens to its failure afterwards needs a row of its own. The error, the
-- attempts and the inputs stay where they were recorded, in run_steps.

-- +goose Up
CREATE TABLE dead_letters (
    id         uuid PRIMARY KEY,
    run_id     uuid        NOT NULL,
    user_id    uuid        NOT NULL,
    node_id    text        NOT NULL,
    created_at timestamptz NOT NULL,
    CONSTRAINT fk_dead_letters_run_id_node_id FOREIGN KEY (run_id, node_id)
        REFERENCES run_steps (run_id, node_id) ON DELETE CASCADE,
    CONSTRAINT uq_dead_letters_run_id UNIQUE (run_id)
);

-- Dead letters of a user, newest first, paginated by (created_at, id).
CREATE INDEX idx_dead_letters_user_id_created_at_id ON dead_letters (user_id, created_at DESC, id DESC);

-- The runs that failed before this table.
INSERT INTO dead_letters (id, run_id, user_id, node_id, created_at)
SELECT gen_random_uuid(), r.id, r.user_id, s.node_id, r.finished_at
FROM runs r
JOIN run_steps s ON s.run_id = r.id AND s.status = 'failed'
WHERE r.status = 'failed' AND r.finished_at IS NOT NULL
ON CONFLICT ON CONSTRAINT uq_dead_letters_run_id DO NOTHING;

-- +goose Down
DROP TABLE dead_letters;
