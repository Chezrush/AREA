-- The deadline of a human review (#347).

-- +goose Up
-- Nobody answered: the review ended as its node says. False while it waits.
ALTER TABLE reviews
    ADD COLUMN timed_out boolean NOT NULL DEFAULT false,
    ADD CONSTRAINT ck_reviews_timed_out CHECK (status <> 'pending' OR NOT timed_out);

-- The scheduler looks for the reviews past their deadline, of every user.
CREATE INDEX idx_reviews_due ON reviews (expires_at) WHERE status = 'pending';

-- +goose Down
DROP INDEX idx_reviews_due;
ALTER TABLE reviews DROP CONSTRAINT ck_reviews_timed_out, DROP COLUMN timed_out;
