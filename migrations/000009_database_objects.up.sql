BEGIN;

CREATE OR REPLACE FUNCTION is_item_in_stock(item_id INT, quantity INT)
RETURNS BOOLEAN
LANGUAGE SQL
AS $func$
SELECT stock >= quantity
FROM items
WHERE id = item_id;
$func$;

CREATE OR REPLACE PROCEDURE increase_item_stock(item_id INT, amount INT)
LANGUAGE SQL
AS $proc$
UPDATE items
SET stock = stock + amount
WHERE id = item_id;
$proc$;

ALTER TABLE items
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMP DEFAULT NOW();

CREATE OR REPLACE FUNCTION update_item_timestamp()
RETURNS TRIGGER
AS $trigger$
BEGIN
    NEW.updated_at := NOW();
RETURN NEW;
END;
$trigger$
LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS items_update_timestamp ON items;

CREATE TRIGGER items_update_timestamp
    BEFORE UPDATE
    ON items
    FOR EACH ROW
    EXECUTE FUNCTION update_item_timestamp();

COMMIT;