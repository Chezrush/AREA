-- name: CreateAuditEvent :exec
INSERT INTO audit_events (id, occurred_at, actor_id, subject_id, assisted_session_id, operation, target, outcome, request_id, approver_id, reason)
VALUES (sqlc.arg(id), sqlc.arg(occurred_at), sqlc.narg(actor_id), sqlc.narg(subject_id), sqlc.narg(assisted_session_id),
        sqlc.arg(operation), sqlc.narg(target), sqlc.arg(outcome), sqlc.narg(request_id), sqlc.narg(approver_id), sqlc.narg(reason));

-- name: ListAuditEvents :many
SELECT * FROM audit_events
WHERE occurred_at >= sqlc.arg(since)
  AND (occurred_at, id) < (sqlc.arg(before_time)::timestamptz, sqlc.arg(before_id)::uuid)
  AND (sqlc.narg(actor_id)::uuid IS NULL OR actor_id = sqlc.narg(actor_id))
  AND (sqlc.narg(subject_id)::uuid IS NULL OR subject_id = sqlc.narg(subject_id))
  AND (sqlc.narg(assisted_session_id)::uuid IS NULL OR assisted_session_id = sqlc.narg(assisted_session_id))
  AND (sqlc.narg(operation)::text IS NULL OR operation = sqlc.narg(operation))
  AND (sqlc.narg(target)::text IS NULL OR target = sqlc.narg(target))
ORDER BY occurred_at DESC, id DESC
LIMIT sqlc.arg(row_limit);
