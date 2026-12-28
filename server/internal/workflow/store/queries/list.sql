-- name: ListWorkflowOverviews :many
-- Every workflow of the user, newest first, without its graph: only the services it uses, once per
-- node and in their order. The number of workflows of a user is limited when one is created.
SELECT workflows.id, workflows.name, workflows.enabled, workflows.created_at,
    ARRAY(
        SELECT node.value ->> 'providerId'
        FROM jsonb_array_elements(workflow_versions.graph -> 'nodes') WITH ORDINALITY AS node(value, position)
        WHERE node.value ->> 'providerId' <> ''
        ORDER BY node.position
    )::text[] AS provider_ids
FROM workflows
JOIN workflow_versions
    ON workflow_versions.workflow_id = workflows.id AND workflow_versions.version = workflows.version
WHERE workflows.user_id = sqlc.arg(user_id)
ORDER BY workflows.created_at DESC, workflows.id DESC;

-- name: ListWorkflows :many
-- Newest first, with their graphs. An identifier of another user's workflow gives nothing.
SELECT sqlc.embed(workflows), sqlc.embed(workflow_versions)
FROM workflows
JOIN workflow_versions
    ON workflow_versions.workflow_id = workflows.id AND workflow_versions.version = workflows.version
WHERE workflows.user_id = sqlc.arg(user_id) AND workflows.id = ANY(sqlc.arg(ids)::uuid[])
ORDER BY workflows.created_at DESC, workflows.id DESC;
