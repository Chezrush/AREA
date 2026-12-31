-- name: ListStaffRoles :many
SELECT role FROM staff_roles WHERE user_id = $1 ORDER BY role;

-- name: GrantStaffRole :exec
-- A second owner is refused by uq_staff_roles_owner, which is not the arbiter here.
INSERT INTO staff_roles (user_id, role, granted_by, granted_at)
VALUES (sqlc.arg(user_id), sqlc.arg(role), sqlc.narg(granted_by), sqlc.arg(now))
ON CONFLICT (user_id, role) DO NOTHING;

-- name: RemoveStaffRole :exec
DELETE FROM staff_roles WHERE user_id = $1 AND role = $2;

-- name: TransferOwner :execrows
UPDATE staff_roles
SET user_id = sqlc.arg(user_id), granted_by = NULL, granted_at = sqlc.arg(now)
WHERE role = 'owner';
