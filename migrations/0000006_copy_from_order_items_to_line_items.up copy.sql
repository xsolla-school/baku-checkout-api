BEGIN;

-- Copy order_items into line_items WITHOUT the id column so line_items_id_seq
-- advances normally (SELECT * would copy ids 1..59 and leave the sequence at 1,
-- causing duplicate-key errors on the next insert).
INSERT INTO line_items (order_id, item_id, price, quantity)
SELECT order_id, item_id, price, quantity FROM order_items;

COMMIT;
