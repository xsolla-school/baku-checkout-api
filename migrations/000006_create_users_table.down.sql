BEGIN;

ALTER TABLE orders      DROP CONSTRAINT IF EXISTS fk_orders_user_id;
ALTER TABLE cart_items  DROP CONSTRAINT IF EXISTS fk_cart_items_user_id;

DROP TABLE IF EXISTS users;

COMMIT;
