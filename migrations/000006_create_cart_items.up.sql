CREATE TABLE cart_items (
                            user_id INTEGER NOT NULL REFERENCES carts(user_id) ON DELETE CASCADE,
                            item_id INTEGER NOT NULL REFERENCES items(id),
                            quantity INTEGER NOT NULL,
                            PRIMARY KEY (user_id, item_id)
);