CREATE TABLE IF NOT EXISTS idempotency_keys (
                                                key TEXT PRIMARY KEY,
                                                order_id UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
    );