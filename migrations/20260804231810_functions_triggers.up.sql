CREATE OR REPLACE FUNCTION is_item_in_stock(
    p_item_id VARCHAR
)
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

IF NOT FOUND THEN
        RETURN FALSE;
END IF;

RETURN current_stock > 0;
END;
$$;

CREATE PROCEDURE increase_item_stock(
    p_item_id VARCHAR,
    p_quantity INT
)LANGUAGE plpgsql
AS $$
BEGIN
    UPDATE items
    SET stock = stock + p_quantity
    WHERE id = p_item_id;
END;
$$;

CREATE OR REPLACE FUNCTION update_item_timestamp()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    NEW.updated_at := NOW();
RETURN NEW;
END;
$$;
CREATE TRIGGER trg_update_item_timestamp
    BEFORE UPDATE
    ON items
    FOR EACH ROW
    EXECUTE FUNCTION update_item_timestamp();
