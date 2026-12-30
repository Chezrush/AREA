-- The newest run of each workflow, for the list of workflows (LatestRuns), without reading the
-- whole history of the user.

-- +goose Up
CREATE INDEX idx_runs_workflow_id_created_at_id ON runs (workflow_id, created_at DESC, id DESC);

-- +goose Down
DROP INDEX idx_runs_workflow_id_created_at_id;
