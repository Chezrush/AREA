-- What a workflow is for, in the words of its user. Empty: none, as for the workflows saved before.

-- +goose Up
ALTER TABLE workflows
    ADD COLUMN description text NOT NULL DEFAULT '',
    ADD CONSTRAINT ck_workflows_description CHECK (char_length(description) <= 280);

-- +goose Down
ALTER TABLE workflows DROP COLUMN description;
