CREATE INDEX idx_orders_user_id_status ON orders (user_id, status);

DROP INDEX IF EXISTS idx_orders_user_id;
DROP INDEX IF EXISTS idx_orders_status;
