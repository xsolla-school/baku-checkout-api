BEGIN;

CREATE TABLE idempotency_records
(
    idempotency_key VARCHAR(255) PRIMARY KEY,
    response        BYTEA,
    status_code     SMALLINT    NOT NULL,
    expiry          TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_idempotency_expiry ON idempotency_records (expiry);

COMMIT;