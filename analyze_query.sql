BEGIN;

INSERT INTO orders (user_id, total_price, status)
SELECT (random() * 999)::int + 1,
       1000,
       (ARRAY['pending', 'paid', 'failed'])[(random() * 2)::int + 1]
FROM generate_series(1, 200000);

DROP INDEX IF EXISTS idx_orders_user_status;
ANALYZE orders;

EXPLAIN (ANALYZE, BUFFERS)
SELECT * FROM orders WHERE user_id = 42 AND status = 'paid';

CREATE INDEX idx_orders_user_status ON orders (user_id, status);
ANALYZE orders;

EXPLAIN (ANALYZE, BUFFERS)
SELECT * FROM orders WHERE user_id = 42 AND status = 'paid';

ROLLBACK;
