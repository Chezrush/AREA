-- Idempotency-Key of the runs asked for (#339): a request sent twice starts one run.

-- +goose Up
CREATE TABLE run_start_keys (
    user_id uuid NOT NULL,
    key     text NOT NULL,
    run_id  uuid NOT NULL,
    CONSTRAINT pk_run_start_keys PRIMARY KEY (user_id, key),
    CONSTRAINT uq_run_start_keys_run_id UNIQUE (run_id),
    -- Checked at the end of the transaction: the key is taken before its run is written, so that a
    -- second request waits for the first one. It goes with its run.
    CONSTRAINT fk_run_start_keys_run_id FOREIGN KEY (run_id) REFERENCES runs (id)
        ON DELETE CASCADE DEFERRABLE INITIALLY DEFERRED
);

-- +goose Down
DROP TABLE run_start_keys;
