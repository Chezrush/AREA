-- Audit log of the back-office actions (ADR 0021 point 8). No foreign key: an entry outlives the
-- change it reports, and deleting an account deletes its entries through the retention role.

-- +goose Up
CREATE TABLE audit_events (
    id                  uuid PRIMARY KEY,
    occurred_at         timestamptz NOT NULL,
    -- Null when no account acted: the command line, or a sign-in that failed.
    actor_id            uuid,
    subject_id          uuid,
    assisted_session_id uuid,
    operation           text NOT NULL CONSTRAINT ck_audit_events_operation CHECK (char_length(operation) BETWEEN 1 AND 100),
    target              text CONSTRAINT ck_audit_events_target CHECK (char_length(target) <= 200),
    outcome             text NOT NULL CONSTRAINT ck_audit_events_outcome CHECK (outcome IN ('succeeded', 'denied', 'failed')),
    request_id          text CONSTRAINT ck_audit_events_request_id CHECK (char_length(request_id) <= 128),
    approver_id         uuid,
    reason              text CONSTRAINT ck_audit_events_reason CHECK (char_length(reason) <= 1000)
);
CREATE INDEX idx_audit_events_occurred_at_id ON audit_events (occurred_at, id);

-- Nothing changes an entry, and only the retention role deletes one. This stops the statements of
-- the service, not its role on purpose: as the owner of the table, it can drop these triggers.
-- +goose StatementBegin
CREATE FUNCTION refuse_audit_change() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'DELETE' AND current_user = 'identity_retention' THEN
        RETURN OLD;
    END IF;
    RAISE EXCEPTION 'audit_events is append-only: % refused', TG_OP USING ERRCODE = 'insufficient_privilege';
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER trg_audit_events_append_only BEFORE UPDATE OR DELETE ON audit_events
    FOR EACH ROW EXECUTE FUNCTION refuse_audit_change();
CREATE TRIGGER trg_audit_events_no_truncate BEFORE TRUNCATE ON audit_events
    FOR EACH STATEMENT EXECUTE FUNCTION refuse_audit_change();

-- db-init creates the retention role; a database without it (tests) has nothing to grant.
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT FROM pg_roles WHERE rolname = 'identity_retention') THEN
        EXECUTE format('GRANT USAGE ON SCHEMA %I TO identity_retention', current_schema());
        GRANT SELECT, DELETE ON audit_events TO identity_retention;
    END IF;
END;
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT FROM pg_roles WHERE rolname = 'identity_retention') THEN
        EXECUTE format('REVOKE USAGE ON SCHEMA %I FROM identity_retention', current_schema());
    END IF;
END;
$$;
-- +goose StatementEnd
DROP TABLE audit_events;
DROP FUNCTION refuse_audit_change();
