BEGIN;

-- Carts
INSERT INTO carts (id, user_id) VALUES 
    (1, 1),
    (2, 2),
    (3, 3);

-- Cart Items
INSERT INTO cart_items (cart_id, item_id, quantity) VALUES 
    (1, 1, 2),
    (1, 4, 1),
    (2, 2, 1);

COMMIT;
