BEGIN;


-- parent cart table tied to user
CREATE TABLE carts(
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL UNIQUE,
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);


CREATE TABLE cart_items (
    id SERIAL PRIMARY KEY,
    cart_id INT NOT NULL REFERENCES carts(id) ON DELETE CASCADE,
    item_id INT NOT NULL REFERENCES items(id),
    quantity INT NOT NULL CHECK (quantity > 0),
    UNIQUE (cart_id, item_id) --to prevent duplicate item rows in the same cart
);

CREATE I NDEX idx_cart_items_cart_id ON cart_items(cart_id);
CREATE INDEX idx_cart_items_item_id ON cart_items(item_id);

COMMIT;
