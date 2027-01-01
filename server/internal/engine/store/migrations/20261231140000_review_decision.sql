-- The answer to a human review (#346).

-- +goose Up
-- The step to queue once approved, known when the run stops: an answer does not read the workflow.
-- A review opened before this column has none, and approving it fails its run with step.node_not_found.
ALTER TABLE reviews
    ADD COLUMN next_node_id text NOT NULL DEFAULT '',
    -- What the user put in place of the value; null when it was approved as it was.
    ADD COLUMN edited_value text,
    ADD CONSTRAINT ck_reviews_edited_value CHECK (edited_value IS NULL OR status = 'approved');
ALTER TABLE reviews ALTER COLUMN next_node_id DROP DEFAULT;

-- +goose Down
ALTER TABLE reviews
    DROP CONSTRAINT ck_reviews_edited_value,
    DROP COLUMN edited_value,
    DROP COLUMN next_node_id;
