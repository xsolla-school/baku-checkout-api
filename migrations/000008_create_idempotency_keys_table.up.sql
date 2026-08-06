BEGIN;

CREATE TABLE IF NOT EXISTS Idempotency_keys (key text PRIMARY KEY , userID int NOT NULL, orderID int NOT NULL REFERENCES orders(id), expireDate timestamp DEFAULT now());

COMMIT;