BEGIN;

-- Drop the constraint we added to the carts table
ALTER TABLE carts DROP CONSTRAINT IF EXISTS fk_carts_users;

-- Drop the new auth and idempotency tables
DROP TABLE IF EXISTS refresh_tokens;
DROP TABLE IF EXISTS idempotency_records;
DROP TABLE IF EXISTS users;

COMMIT;