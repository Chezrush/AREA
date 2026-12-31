-- The lists of the reviews of a user (#491): what waits, the first deadline first, and what was
-- decided, the latest first.

-- +goose Up
ALTER TABLE reviews
    ADD COLUMN decided_at timestamptz,
    ADD CONSTRAINT ck_reviews_decided_at CHECK ((status = 'pending') = (decided_at IS NULL));

CREATE INDEX idx_reviews_pending ON reviews (user_id, expires_at, id) WHERE status = 'pending';
CREATE INDEX idx_reviews_decided ON reviews (user_id, decided_at DESC, id DESC) WHERE status <> 'pending';

-- +goose Down
DROP INDEX idx_reviews_decided;
DROP INDEX idx_reviews_pending;
ALTER TABLE reviews DROP CONSTRAINT ck_reviews_decided_at, DROP COLUMN decided_at;
