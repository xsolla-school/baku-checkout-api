-- +goose Up
CREATE TABLE items (
    id          SERIAL PRIMARY KEY,
    name        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    category    TEXT NOT NULL,
    price       INTEGER NOT NULL CHECK (price >= 0),
    stock_size  INTEGER NOT NULL DEFAULT 0 CHECK (stock_size >= 0),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE orders (
    id          SERIAL PRIMARY KEY,
    user_id     INTEGER NOT NULL,
    total_price INTEGER NOT NULL,
    status      TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE order_items (
    id        SERIAL PRIMARY KEY,
    order_id  INTEGER NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    item_id   INTEGER NOT NULL REFERENCES items(id),
    quantity  INTEGER NOT NULL CHECK (quantity > 0),
    price     INTEGER NOT NULL
);

CREATE TABLE carts (
    id         SERIAL PRIMARY KEY,
    user_id    INTEGER NOT NULL UNIQUE,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE cart_items (
    id        SERIAL PRIMARY KEY,
    cart_id   INTEGER NOT NULL REFERENCES carts(id) ON DELETE CASCADE,
    item_id   INTEGER NOT NULL REFERENCES items(id),
    quantity  INTEGER NOT NULL CHECK (quantity > 0),
    UNIQUE (cart_id, item_id)
);

CREATE TABLE idempotency_records (
    key          TEXT PRIMARY KEY,
    request_body TEXT NOT NULL,
    status_code  INTEGER NOT NULL,
    response     BYTEA NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE idempotency_records;
DROP TABLE cart_items;
DROP TABLE carts;
DROP TABLE order_items;
DROP TABLE orders;
DROP TABLE items;