CREATE TABLE cart_items (
    cart_user_id INT NOT NULL REFERENCES carts(user_id) ON DELETE CASCADE,
    item_id INT NOT NULL REFERENCES items(id),
    quantity INT NOT NULL CHECK (quantity > 0),
    price INT NOT NULL,
    PRIMARY KEY (cart_user_id, item_id)
);
