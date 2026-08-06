-- demo.sql — demos for the mentor review session
-- Run: docker exec -i checkout_api_postgres psql -U postgres -d postgres < demo.sql

ANALYZE orders;

-- ---- 1. Compound index on orders (user_id, status) ----
DROP INDEX IF EXISTS idx_orders_user_id_status;

-- BEFORE: Seq Scan (~11k rows read)
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, user_id, total, status, created_at
FROM orders
WHERE user_id = 900000 AND status = 'paid'
ORDER BY created_at DESC
LIMIT 10;

CREATE INDEX idx_orders_user_id_status ON orders (user_id, status);

-- AFTER: Bitmap Index Scan (~11 rows read)
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, user_id, total, status, created_at
FROM orders
WHERE user_id = 900000 AND status = 'paid'
ORDER BY created_at DESC
LIMIT 10;

SELECT indexname FROM pg_indexes WHERE tablename = 'orders';

-- ---- 2. is_item_in_stock() ----
INSERT INTO items (name, description, price, stock)
VALUES ('__demo__', 'temp', 100, 5)
RETURNING id AS demo_id \gset

SELECT is_item_in_stock(:demo_id, 3)  AS enough,
       is_item_in_stock(:demo_id, 10) AS not_enough,
       is_item_in_stock(999999999)    AS unknown_item,
       is_item_in_stock(:demo_id)     AS default_qty;

-- ---- 3. increase_item_stock() ----
SELECT stock AS stock_before FROM items WHERE id = :demo_id;
CALL increase_item_stock(:demo_id, 10);
SELECT stock AS stock_after FROM items WHERE id = :demo_id;

CALL increase_item_stock(:demo_id, -5);  -- raises: amount must be positive
CALL increase_item_stock(999999999, 5);  -- raises: item not found

-- ---- 4. items.updated_at auto-stamp ----
SELECT created_at, updated_at FROM items WHERE id = :demo_id;
SELECT pg_sleep(1);
UPDATE items SET price = 150 WHERE id = :demo_id;
SELECT created_at, updated_at FROM items WHERE id = :demo_id;
SELECT pg_sleep(1);
UPDATE items SET stock = stock + 1 WHERE id = :demo_id;
SELECT created_at, updated_at FROM items WHERE id = :demo_id;

-- ---- cleanup ----
DELETE FROM items WHERE name = '__demo__';
