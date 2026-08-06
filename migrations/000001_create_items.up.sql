BEGIN;

CREATE TABLE items
(
    id          SERIAL PRIMARY KEY,
    name        VARCHAR(255) NOT NULL,
    description TEXT,
    price       INTEGER      NOT NULL,
    stock       INTEGER      NOT NULL DEFAULT 0,
    created_at  TIMESTAMP    NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_items_price ON items (price);
CREATE INDEX idx_items_name ON items (name);

ALTER TABLE items
    ADD COLUMN updated_at TIMESTAMP NOT NULL DEFAULT NOW();

COMMIT;

CREATE TRIGGER trigger_update_items_timestamp
    BEFORE UPDATE ON items
    FOR EACH ROW
-- Ensures it only updates if data actually changes, preventing unnecessary writes
    WHEN (OLD.* IS DISTINCT FROM NEW.*)
EXECUTE FUNCTION update_timestamp_column();