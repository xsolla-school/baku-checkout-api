BEGIN;
CREATE INDEX idx_orders_user_id_status ON orders (user_id, status);
COMMIT;

EXPLAIN ANALYZE
SELECT * FROM orders
WHERE user_id = 1 AND status = 'paid';