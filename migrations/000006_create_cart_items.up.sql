BEGIN;

CREATE TABLE IF NOT EXISTS cart_items (
    cart_id INT REFERENCES carts(id),
    item_id INT REFERENCES items(ID),
    quantity INT NOT NULL,

    Primary KEY (cart_id, item_id)
);

COMMIT;