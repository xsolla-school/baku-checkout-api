BEGIN;

CREATE TABLE cart_items (
    id      SERIAL  PRIMARY KEY,
    cart_id INTEGER NOT NULL REFERENCES carts (id),
    item_id INTEGER NOT NULL REFERENCES items (id)
);

CREATE INDEX idx_cart_items_order_id ON cart_items (cart_id);
CREATE INDEX idx_cart_items_item_id  ON cart_items (item_id);

COMMIT;
