BEGIN;

CREATE TABLE idempotency_records (
                                     key         VARCHAR(255) PRIMARY KEY,
                                     status_code INTEGER      NOT NULL,
                                     body        BYTEA        NOT NULL,
                                     created_at  TIMESTAMP    NOT NULL DEFAULT NOW()
);

COMMIT;