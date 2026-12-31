-- name: DescribeWorkflowVersions :many
-- The parameters stay in the database: a graph may weigh 256 KiB, and a caller asks for 100 versions.
SELECT workflow_versions.id, workflow_versions.workflow_id, workflow_versions.version, workflows.name,
       jsonb_build_object(
           'nodes', (SELECT jsonb_agg(n.node - 'params'::text - 'condition'::text - 'review'::text ORDER BY n.position)
                     FROM jsonb_array_elements(workflow_versions.graph -> 'nodes') WITH ORDINALITY AS n(node, position)),
           'edges', workflow_versions.graph -> 'edges'
       )::jsonb AS outline
FROM workflow_versions
JOIN workflows ON workflows.id = workflow_versions.workflow_id
WHERE workflow_versions.id = ANY (sqlc.arg(ids)::uuid[]) AND workflows.user_id = sqlc.arg(user_id);

-- name: FindWorkflowsByName :many
-- Letters are compared without their case and their accents (U+0300 to U+036F once decomposed).
SELECT id
FROM workflows
WHERE user_id = sqlc.arg(user_id)
  AND strpos(
      lower(regexp_replace(normalize(name, NFD), '[\u0300-\u036f]', '', 'g')),
      lower(regexp_replace(normalize(sqlc.arg(search)::text, NFD), '[\u0300-\u036f]', '', 'g'))
  ) > 0
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg(row_limit);
