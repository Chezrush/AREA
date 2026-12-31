-- Sessions of ADR 0027: the assurance level, the second step that gave it, the last use, from
-- which a sliding lifetime is counted, and whether it was opened for the back-office, whose
-- lifetimes are shorter.

-- +goose Up
-- An existing session keeps its expiry and counts as just used: nobody is signed out.
ALTER TABLE sessions
    ADD COLUMN aal                  smallint    NOT NULL DEFAULT 1,
    ADD COLUMN second_factor_at     timestamptz,
    ADD COLUMN second_factor_method text,
    ADD COLUMN last_used_at         timestamptz NOT NULL DEFAULT now(),
    ADD COLUMN back_office          boolean     NOT NULL DEFAULT false,
    ADD CONSTRAINT ck_sessions_aal CHECK (aal IN (1, 2)),
    ADD CONSTRAINT ck_sessions_second_factor_method
        CHECK (second_factor_method IN ('totp', 'passkey', 'recovery_code')),
    -- Level 2 has both the time and the method of its second step, level 1 neither.
    ADD CONSTRAINT ck_sessions_second_factor
        CHECK ((aal = 2) = (second_factor_at IS NOT NULL) AND (aal = 2) = (second_factor_method IS NOT NULL));

-- +goose Down
-- Dropping the columns drops their constraints.
ALTER TABLE sessions
    DROP COLUMN aal,
    DROP COLUMN second_factor_at,
    DROP COLUMN second_factor_method,
    DROP COLUMN last_used_at,
    DROP COLUMN back_office;
