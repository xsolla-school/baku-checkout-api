BEGIN;

DELETE FROM cart_items WHERE cart_id IN (1, 2, 3);
DELETE FROM carts WHERE id IN (1, 2, 3);

COMMIT;
