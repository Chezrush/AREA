-- name: CreateSession :execrows
-- A new session is a login, whatever checked who the user is. One statement, so that the time of
-- the last login is that of a session that exists, and that a login challenge opens one session at
-- most: with a challenge that is no longer there, nothing is written. The account is locked before
-- the challenge, in the order of the use of a recovery code (LockFactors): two cannot deadlock.
-- A back-office session is written only for a member of the staff, after a second step.
WITH account AS (
    SELECT users.id FROM users
    WHERE users.id = sqlc.arg(user_id)::uuid
      AND (NOT sqlc.arg(back_office)::boolean
           OR (sqlc.arg(aal)::smallint = 2 AND EXISTS (SELECT 1 FROM staff_roles r WHERE r.user_id = users.id)))
    FOR NO KEY UPDATE
), spent AS (
    DELETE FROM login_challenges
    WHERE login_challenges.id = sqlc.narg(challenge_id)::uuid AND EXISTS (SELECT 1 FROM account)
    RETURNING login_challenges.id
), granted AS (
    SELECT 1 FROM account WHERE sqlc.narg(challenge_id)::uuid IS NULL OR EXISTS (SELECT 1 FROM spent)
), login AS (
    UPDATE users SET last_login_at = sqlc.arg(now)::timestamptz FROM granted WHERE users.id = sqlc.arg(user_id)::uuid
)
INSERT INTO sessions (id, user_id, token_hash, expires_at, created_at, last_used_at,
                      back_office, aal, second_factor_at, second_factor_method)
SELECT sqlc.arg(id)::uuid, sqlc.arg(user_id)::uuid, sqlc.arg(token_hash)::bytea, sqlc.arg(expires_at)::timestamptz,
       sqlc.arg(now)::timestamptz, sqlc.arg(now)::timestamptz, sqlc.arg(back_office)::boolean, sqlc.arg(aal)::smallint,
       sqlc.narg(second_factor_at)::timestamptz, sqlc.narg(second_factor_method)::text
FROM granted;

-- name: GetSessionUser :one
-- The password hash is left out on purpose: this runs on every authenticated request.
-- A session of a member of the staff counts only after a second step and while their TOTP is
-- confirmed: a role given to a signed-in account, or a reopened enrollment, ends its sessions.
-- A back-office session counts only while its account is one of the staff.
SELECT users.id, users.email, users.email_confirmed_at, users.created_at, sessions.expires_at,
       sessions.created_at AS opened_at, sessions.last_used_at, sessions.back_office,
       sessions.aal, sessions.second_factor_at, sessions.second_factor_method,
       ARRAY(SELECT r.role FROM staff_roles r WHERE r.user_id = users.id ORDER BY r.role)::text[] AS roles
FROM sessions
JOIN users ON users.id = sessions.user_id
WHERE sessions.token_hash = sqlc.arg(token_hash) AND sessions.expires_at > sqlc.arg(now)
  AND (NOT sessions.back_office OR EXISTS (SELECT 1 FROM staff_roles r WHERE r.user_id = users.id))
  AND (NOT EXISTS (SELECT 1 FROM staff_roles r WHERE r.user_id = users.id)
       OR (sessions.aal = 2
           AND EXISTS (SELECT 1 FROM totp_credentials t WHERE t.user_id = users.id AND t.confirmed_at IS NOT NULL)));

-- name: UseSession :execrows
-- Changes nothing when the session has been closed or has expired meanwhile.
UPDATE sessions
SET last_used_at = sqlc.arg(now), expires_at = sqlc.arg(expires_at)
WHERE token_hash = sqlc.arg(token_hash) AND expires_at > sqlc.arg(now);

-- name: DeleteUserSessions :execrows
DELETE FROM sessions
WHERE user_id = $1;

-- name: DeleteSession :execrows
DELETE FROM sessions
WHERE token_hash = $1;
