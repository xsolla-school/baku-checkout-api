CREATE TABLE order_items (
                             order_id INTEGER NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
                             item_id INTEGER NOT NULL REFERENCES items(id),
                             quantity INTEGER NOT NULL,
                             price INTEGER NOT NULL,
                             PRIMARY KEY (order_id, item_id)
);