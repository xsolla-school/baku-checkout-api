BEGIN;

ALTER TABLE items ADD COLUMN updated_at TIMESTAMP NOT NULL DEFAULT NOW();

CREATE OR REPLACE FUNCTION item_in_stock(item_id INTEGER, needed INTEGER DEFAULT 1)
RETURNS BOOLEAN
LANGUAGE plpgsql
AS $$
DECLARE
    available INTEGER;
BEGIN
    SELECT stock INTO available FROM items WHERE id = item_id;

    IF available IS NULL THEN
        RETURN FALSE;                       -- item does not exist
    END IF;

    RETURN available >= needed;             -- enough stock on hand?
END;
$$;

CREATE OR REPLACE PROCEDURE increase_stock(item_id INTEGER, amount INTEGER)
LANGUAGE plpgsql
AS $$
BEGIN
    IF amount < 0 THEN
        RAISE EXCEPTION 'amount must be non-negative, got %', amount;
    END IF;

    UPDATE items SET stock = stock + amount WHERE id = item_id;
END;
$$;

CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
  -- can use = too, however = also means compare (==), therefore := is more popular to make it distinct
    NEW.updated_at := NOW();
    RETURN NEW; -- returns the modified row
END;
$$;

CREATE TRIGGER items_set_updated_at
BEFORE UPDATE ON items
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

COMMIT;
