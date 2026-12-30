-- name: ListDependents :many
-- The workflows of a user by provider that their current version uses: the newest ones, with how
-- many there are in all.
SELECT ranked.provider_id::text AS provider_id, ranked.id, ranked.name, ranked.enabled, ranked.total
FROM (
    SELECT used.provider_id, workflows.id, workflows.name, workflows.enabled,
        row_number() OVER (PARTITION BY used.provider_id ORDER BY workflows.created_at DESC, workflows.id DESC) AS position,
        count(*) OVER (PARTITION BY used.provider_id) AS total
    FROM workflows
    JOIN workflow_versions
        ON workflow_versions.workflow_id = workflows.id AND workflow_versions.version = workflows.version
    CROSS JOIN LATERAL (
        SELECT DISTINCT node ->> 'providerId' AS provider_id
        FROM jsonb_array_elements(workflow_versions.graph -> 'nodes') AS node
    ) AS used
    WHERE workflows.user_id = sqlc.arg(user_id) AND used.provider_id = ANY(sqlc.arg(provider_ids)::text[])
) AS ranked
WHERE ranked.position <= sqlc.arg(per_provider)::bigint
ORDER BY ranked.provider_id, ranked.position;
