BEGIN;

ALTER TABLE items
ADD COLUMN updated_at TIMESTAMP NOT NULL DEFAULT NOW();

CREATE OR REPLACE FUNCTION is_item_in_stock(p_item_id INT, p_quantity INT)
RETURNS BOOLEAN
LANGUAGE plpgsql
AS $$
DECLARE
    current_stock INT;
BEGIN
    SELECT stock
    INTO current_stock
    FROM items
    WHERE id = p_item_id;

    IF current_stock IS NULL THEN
        RETURN FALSE;
    END IF;

    RETURN current_stock >= p_quantity;
END;
$$;

CREATE OR REPLACE PROCEDURE increase_item_stock(p_item_id INT, p_quantity INT)
LANGUAGE plpgsql
AS $$
BEGIN
    UPDATE items
    SET stock = stock + p_quantity
    WHERE id = p_item_id;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'item with id % not found', p_item_id;
    END IF;
END;
$$;

CREATE OR REPLACE FUNCTION set_items_updated_at()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$;

CREATE TRIGGER trg_items_updated_at
BEFORE UPDATE ON items
FOR EACH ROW
EXECUTE FUNCTION set_items_updated_at();

COMMIT;
