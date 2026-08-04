BEGIN;

CREATE TABLE orders
(
    id          SERIAL PRIMARY KEY,
    user_id     INTEGER     NOT NULL,
    total_price INTEGER     NOT NULL CHECK (total_price >= 0),
    status      VARCHAR(20) NOT NULL CHECK (status IN ('pending', 'paid', 'failed')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_orders_user_created ON orders (user_id, created_at DESC);
CREATE INDEX idx_orders_user_status ON orders (user_id, status);

COMMIT;
