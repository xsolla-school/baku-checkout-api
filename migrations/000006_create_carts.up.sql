BEGIN;

CREATE TABLE IF NOT EXISTS carts (
                                     user_id    INTEGER PRIMARY KEY,
                                     cart_id    VARCHAR(255) NOT NULL,
                                     updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS cart_items (
                                          id       SERIAL PRIMARY KEY,
                                          user_id  INTEGER NOT NULL REFERENCES carts(user_id) ON DELETE CASCADE,
                                          item_id  INTEGER NOT NULL REFERENCES items(id) ON DELETE CASCADE,
                                          quantity INTEGER NOT NULL CHECK (quantity > 0),
                                          price    INTEGER NOT NULL CHECK (price >= 0),
                                          UNIQUE(user_id, item_id)
);

COMMIT;