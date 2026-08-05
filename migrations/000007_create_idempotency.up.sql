BEGIN;

CREATE TABLE IF NOT EXISTS idempotency (
                                           key          VARCHAR(255) PRIMARY KEY,
                                           status_code  INTEGER NOT NULL,
                                           response_body BYTEA NOT NULL,
                                           request_body  BYTEA NOT NULL,
                                           created_at   TIMESTAMP NOT NULL DEFAULT NOW()
);

COMMIT;