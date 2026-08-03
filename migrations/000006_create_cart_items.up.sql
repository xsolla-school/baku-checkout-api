BEGIN;

CREATE TABLE cart_items (
    cart_id  INTEGER NOT NULL REFERENCES carts(id) ON DELETE CASCADE,
    item_id  INTEGER NOT NULL REFERENCES items(id) ON DELETE CASCADE,
    quantity INTEGER NOT NULL,
    PRIMARY KEY (cart_id, item_id)
);

COMMIT;
