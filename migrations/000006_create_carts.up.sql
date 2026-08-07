BEGIN;

CREATE TABLE cart (
    id         SERIAL PRIMARY KEY,
    user_id    INTEGER NOT NULL UNIQUE REFERENCES users (id),
    expires_at TIMESTAMPTZ NOT NULL DEFAULT (NOW() + INTERVAL '30 minutes')
);

CREATE TABLE cart_items (
    id SERIAL PRIMARY KEY,
    cart_id  INTEGER NOT NULL REFERENCES cart (id) ON DELETE CASCADE,
    item_id  INTEGER NOT NULL REFERENCES items (id),
    price    INTEGER NOT NULL CHECK (price >= 0),
    quantity INTEGER NOT NULL CHECK (quantity > 0)
);

CREATE INDEX idx_cart_user_id
    ON cart (user_id);

CREATE INDEX idx_cart_expires_at
    ON cart (expires_at);

CREATE INDEX idx_cart_items_cart_id
    ON cart_items (cart_id);

CREATE INDEX idx_cart_items_item_id
    ON cart_items (item_id);

COMMIT;
