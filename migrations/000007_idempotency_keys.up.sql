BEGIN;

CREATE TABLE idempotency_keys (
    key          VARCHAR(255) PRIMARY KEY,
    request_hash VARCHAR(64)  NOT NULL,
    payment_id   INTEGER      NOT NULL DEFAULT 0,
    user_id      INTEGER      NOT NULL,
    status       VARCHAR(50)  NOT NULL DEFAULT 'PENDING',
    expires_at   TIMESTAMPTZ  NOT NULL DEFAULT (NOW() + INTERVAL '24 hours'), CONSTRAINT chk_idempotency_status CHECK (status IN ('PENDING', 'SUCCESSFUL'))
);

CREATE INDEX idx_idempotency_keys_expires_at ON idempotency_keys (expires_at);

COMMIT;