BEGIN;

CREATE TABLE idempotency_records (
    key VARCHAR(255) PRIMARY KEY,
    request_body BYTEA NOT NULL,
    status_code INT NOT NULL,
    response_body BYTEA,
    completed BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_idempotency_records_created_at ON idempotency_records(created_at);

COMMIT;