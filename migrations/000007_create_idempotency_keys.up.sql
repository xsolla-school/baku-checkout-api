BEGIN;

CREATE TABLE idempotency_keys (
    key         VARCHAR(255) PRIMARY KEY,
    response    BYTEA        NOT NULL,
    status_code INTEGER      NOT NULL,
    expiry      TIMESTAMP    NOT NULL
);

COMMIT;
