CREATE TABLE cart_items (
                            id SERIAL PRIMARY KEY,
                            cart_id TEXT NOT NULL,
                            item_id INT NOT NULL,
                            quantity INT NOT NULL CHECK (quantity > 0),
                            price INT NOT NULL CHECK (price >= 0),

                            FOREIGN KEY (cart_id) REFERENCES carts(id) ON DELETE CASCADE,
                            FOREIGN KEY (item_id) REFERENCES items(id)
);