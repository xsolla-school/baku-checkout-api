BEGIN;

CREATE TABLE idempotency_records (
    key         VARCHAR(255) PRIMARY KEY,
    status_code INTEGER      NOT NULL,
    response    BYTEA        NOT NULL,
    expiry      TIMESTAMP    NOT NULL,
    created_at  TIMESTAMP    NOT NULL DEFAULT NOW()
);

COMMIT;

