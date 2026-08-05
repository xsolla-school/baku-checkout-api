BEGIN;

CREATE TABLE line_items
(
    id       SERIAL PRIMARY KEY,
    cart_id  TEXT    NOT NULL REFERENCES carts ON DELETE CASCADE,
    item_id  INTEGER NOT NULL,
    quantity INTEGER NOT NULL,
    price    INTEGER NOT NULL
);

COMMIT;