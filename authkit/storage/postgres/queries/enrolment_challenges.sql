-- name: CreateEnrolmentChallenge :one
-- One challenge per account. The attempts and the sends carry over from a replaced one, so that
-- signing in again gives no new guesses and floods no mailbox. Nothing is written when a limit is
-- reached, nor in place of a live challenge whose code was accepted.
WITH saved AS (
    INSERT INTO enrolment_challenges AS c (user_id, token_hash, code_hash, attempts_since, sends_since, expires_at, created_at, back_office)
    VALUES (sqlc.arg(user_id), sqlc.arg(token_hash), sqlc.arg(code_hash), sqlc.arg(now), sqlc.arg(now), sqlc.arg(expires_at), sqlc.arg(now), sqlc.arg(back_office))
    ON CONFLICT (user_id) DO UPDATE
    SET token_hash = EXCLUDED.token_hash, code_hash = EXCLUDED.code_hash, verified_at = NULL,
        expires_at = EXCLUDED.expires_at, created_at = EXCLUDED.created_at, back_office = EXCLUDED.back_office,
        attempts = CASE WHEN c.attempts_since > sqlc.arg(attempts_window_start)::timestamptz THEN c.attempts ELSE 0 END,
        attempts_since = CASE WHEN c.attempts_since > sqlc.arg(attempts_window_start)::timestamptz THEN c.attempts_since
                              ELSE EXCLUDED.attempts_since END,
        sends = CASE WHEN c.sends_since > sqlc.arg(sends_window_start)::timestamptz THEN c.sends + 1 ELSE 1 END,
        sends_since = CASE WHEN c.sends_since > sqlc.arg(sends_window_start)::timestamptz THEN c.sends_since
                           ELSE EXCLUDED.sends_since END
    WHERE (c.attempts < sqlc.arg(max_attempts)::smallint OR c.attempts_since <= sqlc.arg(attempts_window_start)::timestamptz)
      AND (c.sends < sqlc.arg(max_sends)::smallint OR c.sends_since <= sqlc.arg(sends_window_start)::timestamptz)
      AND c.created_at <= sqlc.arg(sent_before)::timestamptz
      AND (c.verified_at IS NULL OR c.expires_at <= EXCLUDED.created_at)
    RETURNING c.user_id
)
SELECT users.locale FROM users JOIN saved ON saved.user_id = users.id;

-- name: GetEnrolmentLimits :one
SELECT verified_at, attempts, attempts_since, sends, sends_since, expires_at, created_at
FROM enrolment_challenges WHERE user_id = $1;

-- name: TryEnrolmentCode :one
-- Counts the attempt and checks the code in one statement, so that attempts sent at once cannot
-- pass the limit and a code is accepted once.
UPDATE enrolment_challenges c
SET attempts = c.attempts + 1,
    verified_at = CASE WHEN c.code_hash = sqlc.arg(code_hash)::bytea THEN sqlc.arg(now)::timestamptz END,
    expires_at = CASE WHEN c.code_hash = sqlc.arg(code_hash)::bytea THEN sqlc.arg(verified_expires_at)::timestamptz ELSE c.expires_at END
FROM users
WHERE users.id = c.user_id
  AND c.token_hash = sqlc.arg(token_hash)
  AND c.expires_at > sqlc.arg(now)::timestamptz
  AND c.attempts < sqlc.arg(max_attempts)::smallint
  AND c.verified_at IS NULL
RETURNING (c.verified_at IS NOT NULL)::boolean AS verified, c.back_office, users.id, users.email, users.email_confirmed_at, users.created_at;

-- name: GetEnrolmentChallenge :one
SELECT (c.verified_at IS NOT NULL)::boolean AS verified, c.back_office, users.id, users.email, users.email_confirmed_at, users.created_at
FROM enrolment_challenges c
JOIN users ON users.id = c.user_id
WHERE c.token_hash = sqlc.arg(token_hash) AND c.expires_at > sqlc.arg(now);

-- name: EndEnrolment :exec
WITH closed AS (
    DELETE FROM sessions WHERE sessions.user_id = sqlc.arg(user_id)
)
DELETE FROM enrolment_challenges WHERE enrolment_challenges.token_hash = sqlc.arg(token_hash);

-- name: DeleteEnrolmentChallengeOfUser :exec
DELETE FROM enrolment_challenges WHERE user_id = $1;
