-- +goose Up

-- Wipe existing test data so the new foreign keys can be added cleanly
DELETE FROM order_items;
DELETE FROM orders;
DELETE FROM cart_items;
DELETE FROM carts;
DELETE FROM idempotency_records;

CREATE TABLE users (
    id            SERIAL PRIMARY KEY,
    username      TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE orders
    ADD CONSTRAINT orders_user_id_fkey
    FOREIGN KEY (user_id) REFERENCES users(id);

ALTER TABLE carts
    ADD CONSTRAINT carts_user_id_fkey
    FOREIGN KEY (user_id) REFERENCES users(id);

-- +goose Down
ALTER TABLE carts DROP CONSTRAINT carts_user_id_fkey;
ALTER TABLE orders DROP CONSTRAINT orders_user_id_fkey;
DROP TABLE users;