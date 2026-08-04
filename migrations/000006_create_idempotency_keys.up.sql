BEGIN;

CREATE TABLE idempotency_keys
(
    id         SERIAL PRIMARY KEY,
    user_id    INTEGER      NOT NULL,
    key        VARCHAR(255) NOT NULL,
    order_id   INTEGER REFERENCES orders (id),
    status     VARCHAR(20)  NOT NULL CHECK (status IN ('in_progress', 'succeeded', 'failed')),
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, key)
);

CREATE INDEX idx_idempotency_created_at ON idempotency_keys (created_at);

COMMIT;
