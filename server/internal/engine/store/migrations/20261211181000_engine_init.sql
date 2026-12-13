-- Engine tables: hooks, the events they saw, runs and their steps (ADR 0003, ADR 0006).
-- Names are unqualified: the engine role has search_path = engine.

-- +goose Up
CREATE TABLE hooks (
    id                  uuid PRIMARY KEY,
    workflow_id         uuid        NOT NULL,
    revision            bigint      NOT NULL,
    user_id             uuid        NOT NULL,
    workflow_version_id uuid        NOT NULL,
    trigger_node_id     text        NOT NULL,
    provider_id         text        NOT NULL,
    trigger_id          text        NOT NULL,
    connection_id       uuid        NOT NULL,
    params              jsonb       NOT NULL DEFAULT '{}',
    enabled             boolean     NOT NULL,
    poll_interval       interval    NOT NULL,
    next_poll_at        timestamptz NOT NULL,
    cursor              bytea,
    cursor_version      bigint      NOT NULL DEFAULT 0,
    created_at          timestamptz NOT NULL DEFAULT now(),
    updated_at          timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT uq_hooks_workflow_id UNIQUE (workflow_id),
    CONSTRAINT ck_hooks_poll_interval CHECK (poll_interval > interval '0')
);

-- The scheduler claims enabled hooks whose poll is due.
CREATE INDEX idx_hooks_next_poll_at ON hooks (next_poll_at) WHERE enabled;

CREATE TABLE hook_events (
    id          uuid PRIMARY KEY,
    hook_id     uuid        NOT NULL,
    external_id text        NOT NULL,
    occurred_at timestamptz NOT NULL,
    outputs     jsonb       NOT NULL DEFAULT '{}',
    created_at  timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT fk_hook_events_hook_id FOREIGN KEY (hook_id) REFERENCES hooks (id) ON DELETE CASCADE,
    CONSTRAINT uq_hook_events_hook_id_external_id UNIQUE (hook_id, external_id)
);

CREATE TABLE runs (
    id                  uuid PRIMARY KEY,
    workflow_id         uuid        NOT NULL,
    workflow_version_id uuid        NOT NULL,
    user_id             uuid        NOT NULL,
    hook_event_id       uuid        NOT NULL,
    status              text        NOT NULL DEFAULT 'queued',
    trigger_outputs     jsonb       NOT NULL DEFAULT '{}',
    error_code          text,
    created_at          timestamptz NOT NULL DEFAULT now(),
    started_at          timestamptz,
    finished_at         timestamptz,
    CONSTRAINT fk_runs_hook_event_id FOREIGN KEY (hook_event_id) REFERENCES hook_events (id),
    CONSTRAINT uq_runs_hook_event_id UNIQUE (hook_event_id),
    CONSTRAINT ck_runs_status CHECK (status IN (
        'queued', 'running', 'retrying', 'suspended',
        'succeeded', 'failed', 'rejected', 'expired'))
);

-- Run history of a user, newest first, paginated by (created_at, id).
CREATE INDEX idx_runs_user_id_created_at_id ON runs (user_id, created_at DESC, id DESC);

CREATE TABLE run_steps (
    id          uuid PRIMARY KEY,
    run_id      uuid        NOT NULL,
    node_id     text        NOT NULL,
    status      text        NOT NULL DEFAULT 'running',
    attempt     integer     NOT NULL DEFAULT 1,
    inputs      jsonb       NOT NULL DEFAULT '{}',
    outputs     jsonb       NOT NULL DEFAULT '{}',
    error_code  text,
    created_at  timestamptz NOT NULL DEFAULT now(),
    started_at  timestamptz,
    finished_at timestamptz,
    CONSTRAINT fk_run_steps_run_id FOREIGN KEY (run_id) REFERENCES runs (id) ON DELETE CASCADE,
    CONSTRAINT uq_run_steps_run_id_node_id UNIQUE (run_id, node_id),
    CONSTRAINT ck_run_steps_status CHECK (status IN (
        'running', 'retrying', 'succeeded', 'failed', 'skipped')),
    CONSTRAINT ck_run_steps_attempt CHECK (attempt >= 1)
);

-- Contract § 9: a finished run is immutable.
-- +goose StatementBegin
CREATE FUNCTION refuse_finished_run_change() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF OLD.status IN ('succeeded', 'failed', 'rejected', 'expired') THEN
        RAISE EXCEPTION 'run % is finished (%) and cannot change', OLD.id, OLD.status
            USING ERRCODE = 'check_violation';
    END IF;
    RETURN COALESCE(NEW, OLD);
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER trg_runs_refuse_finished_change
    BEFORE UPDATE OR DELETE ON runs
    FOR EACH ROW EXECUTE FUNCTION refuse_finished_run_change();

-- +goose Down
DROP TRIGGER trg_runs_refuse_finished_change ON runs;
DROP FUNCTION refuse_finished_run_change();
DROP TABLE run_steps;
DROP TABLE runs;
DROP TABLE hook_events;
DROP TABLE hooks;
