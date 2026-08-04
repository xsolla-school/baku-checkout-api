BEGIN;

ALTER TABLE orders ADD COLUMN idempotency_key VARCHAR(255);

UPDATE orders
SET idempotency_key = gen_random_uuid()::text
WHERE idempotency_key IS NULL;

ALTER TABLE orders ALTER COLUMN idempotency_key SET NOT NULL;
ALTER TABLE orders ADD CONSTRAINT orders_idempotency_key_unique UNIQUE (idempotency_key);

CREATE UNIQUE INDEX idx_orders_idempotency_key ON orders (idempotency_key);

COMMIT;
