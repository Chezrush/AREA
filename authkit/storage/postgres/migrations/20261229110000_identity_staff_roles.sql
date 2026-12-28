-- Platform roles of the staff (ADR 0027). Team roles are another table (ADR 0020).

-- +goose Up
CREATE TABLE staff_roles (
    user_id    uuid NOT NULL CONSTRAINT fk_staff_roles_user_id REFERENCES users (id) ON DELETE CASCADE,
    role       text NOT NULL CONSTRAINT ck_staff_roles_role
        CHECK (role IN ('owner', 'admin', 'support', 'ops', 'privacy', 'product', 'read_only', 'dev')),
    -- Null when granted from the command line of the server.
    granted_by uuid CONSTRAINT fk_staff_roles_granted_by REFERENCES users (id) ON DELETE SET NULL,
    granted_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, role)
);
-- At most one owner.
CREATE UNIQUE INDEX uq_staff_roles_owner ON staff_roles (role) WHERE role = 'owner';
CREATE INDEX idx_staff_roles_granted_by ON staff_roles (granted_by);

-- +goose Down
DROP TABLE staff_roles;
