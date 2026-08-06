ALTER TABLE order_items
DROP CONSTRAINT IF EXISTS fk_order_items_item;

ALTER TABLE orders
DROP CONSTRAINT IF EXISTS fk_orders_user;