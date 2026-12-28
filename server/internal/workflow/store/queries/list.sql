-- name: ListWorkflowOverviews :many
-- Every workflow of the user, newest first, without its graph: only the services it uses, once per
-- node and in their order. The number of workflows of a user is limited when one is created.
-- matches compares letters without their case and their accents (U+0300 to U+036F once decomposed). It
-- is true for every workflow when search is empty.
SELECT workflows.id, workflow_versions.id AS version_id, workflows.enabled, workflows.created_at,
    (strpos(
        lower(regexp_replace(normalize(workflows.name || chr(10) || workflows.description, NFD), '[\u0300-\u036f]', '', 'g')),
        lower(regexp_replace(normalize(sqlc.arg(search)::text, NFD), '[\u0300-\u036f]', '', 'g'))
    ) > 0)::boolean AS matches,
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
