BEGIN;

CREATE TABLE IF NOT EXISTS carts (
    id TEXT PRIMARY KEY,
    user_id BIGINT UNIQUE NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS cart_items (
    cart_id TEXT REFERENCES carts(id) ON DELETE CASCADE,
    item_id BIGINT REFERENCES items(id) ON DELETE CASCADE,
    quantity BIGINT NOT NULL CHECK (quantity > 0),
    PRIMARY KEY (cart_id, item_id)
);

COMMIT;