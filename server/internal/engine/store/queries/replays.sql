-- name: KeepMissingDeadLetter :exec
-- A worker of an earlier version fails a run without its dead letter.
INSERT INTO dead_letters (id, run_id, user_id, node_id, created_at)
SELECT gen_random_uuid(), r.id, r.user_id, s.node_id, r.finished_at
FROM runs r
JOIN run_steps s ON s.run_id = r.id AND s.status = 'failed'
WHERE r.id = $1 AND r.user_id = $2 AND r.status = 'failed' AND r.finished_at IS NOT NULL
ON CONFLICT ON CONSTRAINT uq_dead_letters_run_id DO NOTHING;

-- name: LockDeadLetterOfRun :one
-- Held until the replay is stored: two requests go one after the other.
SELECT id, node_id, replay_run_id, replay_key
FROM dead_letters
WHERE run_id = $1 AND user_id = $2
FOR UPDATE;

-- name: UserHasRun :one
SELECT EXISTS (SELECT 1 FROM runs WHERE id = $1 AND user_id = $2);

-- name: InsertReplay :exec
INSERT INTO runs (id, workflow_id, workflow_version_id, user_id, hook_event_id, trigger_outputs, trigger_provider_id,
                  trace_id, replay_of, first_run_id)
SELECT @id, o.workflow_id, o.workflow_version_id, o.user_id, o.hook_event_id, o.trigger_outputs, o.trigger_provider_id,
       sqlc.narg(trace_id), o.id, COALESCE(o.first_run_id, o.id)
FROM runs o
WHERE o.id = @original_id;

-- name: ReuseSteps :exec
-- What the original did before its failure, and the branch it did not take. provider_id is left out:
-- stats_provider_daily counts the calls to a provider, and a reused step makes none.
INSERT INTO run_steps (id, run_id, node_id, status, attempt, inputs, outputs, created_at, started_at, finished_at,
                       skipped_reason, reused)
SELECT gen_random_uuid(), @run_id, node_id, status, attempt, inputs, outputs, created_at, started_at, finished_at,
       skipped_reason, status = 'succeeded'
FROM run_steps
WHERE run_steps.run_id = @original_id AND (status = 'succeeded' OR skipped_reason = 'branch_not_taken');

-- name: CloseDeadLetter :exec
UPDATE dead_letters
SET replay_run_id = @replay_run_id, replayed_at = now(), replay_key = sqlc.narg(replay_key)
WHERE id = @id;
