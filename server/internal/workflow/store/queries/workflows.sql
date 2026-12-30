-- name: CreateWorkflow :one
-- Followed by CreateWorkflowVersion in the same transaction: the commit fails without it.
INSERT INTO workflows (id, user_id, name, description, enabled, created_at, updated_at)
VALUES (sqlc.arg(id), sqlc.arg(user_id), sqlc.arg(name), sqlc.arg(description), sqlc.arg(enabled),
    sqlc.arg(now), sqlc.arg(now))
RETURNING *;

-- name: LockWorkflowCreation :exec
-- Waits for the other creations of the user. Released at the end of the transaction.
SELECT pg_advisory_xact_lock(hashtextextended('workflow-creation:' || sqlc.arg(owner)::text, 0));

-- name: CountWorkflows :one
SELECT count(*) FROM workflows WHERE user_id = sqlc.arg(user_id);

-- name: UpdateWorkflow :one
-- Takes the next version number. The row stays locked until the transaction ends, so two saves
-- never take the same one. Followed by CreateWorkflowVersion in the same transaction. A null
-- argument keeps the stored value.
UPDATE workflows
SET name = COALESCE(sqlc.narg(name), name),
    description = COALESCE(sqlc.narg(description), description),
    enabled = COALESCE(sqlc.narg(enabled), enabled),
    version = version + 1, revision = revision + 1, updated_at = sqlc.arg(now)
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id)
RETURNING *;

-- name: CreateWorkflowVersion :one
INSERT INTO workflow_versions (id, workflow_id, version, graph, created_at)
VALUES (sqlc.arg(id), sqlc.arg(workflow_id), sqlc.arg(version), sqlc.arg(graph), sqlc.arg(now))
RETURNING *;

-- name: PatchWorkflow :one
-- No new version. A null argument keeps the stored value. With enabled, the revision is raised even
-- when the state is the same, to send the hook again.
UPDATE workflows
SET name = COALESCE(sqlc.narg(name), name),
    description = COALESCE(sqlc.narg(description), description),
    enabled = COALESCE(sqlc.narg(enabled), enabled),
    revision = revision + CASE WHEN sqlc.narg(enabled)::boolean IS NULL THEN 0 ELSE 1 END,
    updated_at = sqlc.arg(now)
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id)
RETURNING *;

-- name: DeleteWorkflow :execrows
-- Removes every version with it, only at the revision the caller disabled: a new hook committed
-- since then would stay enabled in engine, so nothing is deleted.
DELETE FROM workflows
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id) AND revision = sqlc.arg(revision);

-- name: GetWorkflow :one
SELECT sqlc.embed(workflows), sqlc.embed(workflow_versions)
FROM workflows
JOIN workflow_versions
    ON workflow_versions.workflow_id = workflows.id AND workflow_versions.version = workflows.version
WHERE workflows.id = sqlc.arg(id) AND workflows.user_id = sqlc.arg(user_id);

-- name: GetWorkflowVersion :one
SELECT workflow_versions.*
FROM workflow_versions
JOIN workflows ON workflows.id = workflow_versions.workflow_id
WHERE workflow_versions.id = sqlc.arg(id) AND workflows.user_id = sqlc.arg(user_id);

-- name: ListWorkflows :many
-- Newest first. The cursor is the (created_at, id) of the last workflow of the previous page;
-- both are absent for the first page.
SELECT sqlc.embed(workflows), sqlc.embed(workflow_versions)
FROM workflows
JOIN workflow_versions
    ON workflow_versions.workflow_id = workflows.id AND workflow_versions.version = workflows.version
WHERE workflows.user_id = sqlc.arg(user_id)
    AND (
        sqlc.narg(before_created_at)::timestamptz IS NULL
        OR (workflows.created_at, workflows.id) < (sqlc.narg(before_created_at)::timestamptz, sqlc.narg(before_id)::uuid)
    )
ORDER BY workflows.created_at DESC, workflows.id DESC
LIMIT sqlc.arg(page_size);

-- name: LockIdempotencyKey :one
-- False while another transaction creates with this key. Released at the end of the transaction.
SELECT pg_try_advisory_xact_lock(hashtextextended(sqlc.arg(owner_and_key)::text, 0));

-- name: CreateIdempotencyKey :execrows
-- No row when the user has already used the key.
INSERT INTO idempotency_keys (id, user_id, key, request_digest, workflow_id, version_id, created_at)
VALUES (sqlc.arg(id), sqlc.arg(user_id), sqlc.arg(key), sqlc.arg(request_digest), sqlc.arg(workflow_id),
    sqlc.arg(version_id), sqlc.arg(now))
ON CONFLICT ON CONSTRAINT uq_idempotency_keys_user_id_key DO NOTHING;

-- name: GetIdempotencyKey :one
SELECT * FROM idempotency_keys WHERE user_id = sqlc.arg(user_id) AND key = sqlc.arg(key);

-- name: ListWorkflowVersions :many
-- Newest first, without the graphs. before is the number of the last version of the previous page,
-- null for the first page.
SELECT workflow_versions.id, workflow_versions.version, workflow_versions.created_at,
    COALESCE(jsonb_array_length(workflow_versions.graph -> 'nodes'), 0)::integer AS node_count
FROM workflow_versions
JOIN workflows ON workflows.id = workflow_versions.workflow_id
WHERE workflows.id = sqlc.arg(workflow_id) AND workflows.user_id = sqlc.arg(user_id)
    AND (sqlc.narg(before)::integer IS NULL OR workflow_versions.version < sqlc.narg(before)::integer)
ORDER BY workflow_versions.version DESC
LIMIT sqlc.arg(page_size);

-- name: GetWorkflowVersionByNumber :one
SELECT workflow_versions.*
FROM workflow_versions
JOIN workflows ON workflows.id = workflow_versions.workflow_id
WHERE workflows.id = sqlc.arg(workflow_id) AND workflows.user_id = sqlc.arg(user_id)
    AND workflow_versions.version = sqlc.arg(version);
