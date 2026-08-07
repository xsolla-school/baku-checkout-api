CREATE TABLE idempotency_records (
                                     id SERIAL PRIMARY KEY,
                                     idempotency_key TEXT UNIQUE NOT NULL,
                                     order_id INT NOT NULL REFERENCES orders(id),
                                     created_at TIMESTAMP NOT NULL DEFAULT NOW()
);