-- Workflow tables: the workflows of the users and every saved version of their graphs.
-- Names are unqualified: the workflow role has search_path = workflow.
-- user_id has no foreign key: accounts live in the identity schema (contract § 1).

-- +goose Up
CREATE TABLE workflows (
    id         uuid PRIMARY KEY,
    user_id    uuid        NOT NULL,
    name       text        NOT NULL,
    -- No default: the caller states whether a workflow starts enabled.
    enabled    boolean     NOT NULL,
    -- Number of the current version.
    version    integer     NOT NULL DEFAULT 1,
    -- Orders the hook states sent to engine (SetHook): raised by every change.
    revision   bigint      NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT ck_workflows_name CHECK (char_length(name) BETWEEN 1 AND 100)
);

-- Workflows of a user, newest first, paginated by (created_at, id).
CREATE INDEX idx_workflows_user_id_created_at_id ON workflows (user_id, created_at DESC, id DESC);

CREATE TABLE workflow_versions (
    id          uuid PRIMARY KEY,
    workflow_id uuid        NOT NULL,
    version     integer     NOT NULL,
    graph       jsonb       NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT fk_workflow_versions_workflow_id FOREIGN KEY (workflow_id) REFERENCES workflows (id) ON DELETE CASCADE,
    CONSTRAINT uq_workflow_versions_workflow_id_version UNIQUE (workflow_id, version),
    CONSTRAINT ck_workflow_versions_version CHECK (version >= 1)
);

-- A workflow always has its current version. Checked at commit, because the two rows are
-- written one after the other in the same transaction.
ALTER TABLE workflows ADD CONSTRAINT fk_workflows_current_version
    FOREIGN KEY (id, version) REFERENCES workflow_versions (workflow_id, version)
    DEFERRABLE INITIALLY DEFERRED;

-- Contract § 18: a run references a version that never changes. Deletion stays possible: it
-- removes a workflow with all its versions.
-- +goose StatementBegin
CREATE FUNCTION refuse_workflow_version_change() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'workflow version % cannot change', OLD.id
        USING ERRCODE = 'check_violation';
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER trg_workflow_versions_refuse_change
    BEFORE UPDATE ON workflow_versions
    FOR EACH ROW EXECUTE FUNCTION refuse_workflow_version_change();

-- +goose Down
ALTER TABLE workflows DROP CONSTRAINT fk_workflows_current_version;
DROP TRIGGER trg_workflow_versions_refuse_change ON workflow_versions;
DROP FUNCTION refuse_workflow_version_change();
DROP TABLE workflow_versions;
DROP TABLE workflows;
