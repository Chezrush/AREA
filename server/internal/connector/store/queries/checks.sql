-- name: ListConnectionStatuses :many
SELECT provider_id, status
FROM connections
WHERE user_id = sqlc.arg(user_id) AND provider_id = ANY(sqlc.arg(provider_ids)::text[]);
