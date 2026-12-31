-- A challenge records that the sign-in asked for the back-office (ADR 0018): the session that ends
-- it gets what the first request asked for, whatever the second one says.

-- +goose Up
ALTER TABLE login_challenges ADD COLUMN back_office boolean NOT NULL DEFAULT false;
ALTER TABLE enrolment_challenges ADD COLUMN back_office boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE login_challenges DROP COLUMN back_office;
ALTER TABLE enrolment_challenges DROP COLUMN back_office;
