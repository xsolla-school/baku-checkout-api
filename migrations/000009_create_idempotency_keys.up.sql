CREATE TABLE idempotency_keys (
    idempotency_key TEXT PRIMARY KEY,
    response_body BYTEA NOT NULL,
    status_code INT NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);
