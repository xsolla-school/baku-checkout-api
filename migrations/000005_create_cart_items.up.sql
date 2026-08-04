BEGIN;

CREATE TABLE cart_items (
    user_id  INTEGER NOT NULL,
    item_id  INTEGER NOT NULL REFERENCES items (id),
    price    INTEGER NOT NULL CHECK (price >= 0),
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    PRIMARY KEY (user_id, item_id)
);

CREATE INDEX idx_cart_items_user_id ON cart_items (user_id);
CREATE INDEX idx_cart_items_item_id  ON cart_items (item_id);

COMMIT;
