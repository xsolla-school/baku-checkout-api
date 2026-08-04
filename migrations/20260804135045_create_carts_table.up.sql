CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS carts (
                                     id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id BIGINT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
    );

CREATE TABLE IF NOT EXISTS cart_items (
                                          cart_id UUID NOT NULL REFERENCES carts(id) ON DELETE CASCADE,
    item_id VARCHAR(100) NOT NULL REFERENCES items(id),
    quantity INT NOT NULL CHECK (quantity > 0),
    PRIMARY KEY (cart_id, item_id)
    );