CREATE TABLE idempotency_records (
                                     key TEXT PRIMARY KEY,
                                     status_code INTEGER NOT NULL,
                                     response_body BYTEA NOT NULL,
                                     created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);