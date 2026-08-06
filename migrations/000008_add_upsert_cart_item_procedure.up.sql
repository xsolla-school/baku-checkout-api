
ALTER TABLE items
    ADD COLUMN updated_at TIMESTAMP NOT NULL DEFAULT NOW();


CREATE OR REPLACE FUNCTION is_item_in_stock(
    p_item_id INT,
    p_quantity INT
)
RETURNS BOOLEAN
LANGUAGE plpgsql
AS $$
DECLARE
v_stock INT;
BEGIN
SELECT stock_size
INTO v_stock
FROM items
WHERE id = p_item_id;

IF NOT FOUND THEN
        RETURN FALSE;
END IF;

RETURN v_stock >= p_quantity;
END;
$$;


CREATE OR REPLACE PROCEDURE increase_item_stock(
    p_item_id INT,
    p_amount INT
)
LANGUAGE plpgsql
AS $$
BEGIN
    IF p_amount <= 0 THEN
        RAISE EXCEPTION 'Amount must be greater than zero';
END IF;

UPDATE items
SET stock_size = stock_size + p_amount
WHERE id = p_item_id;

IF NOT FOUND THEN
        RAISE EXCEPTION 'Item not found';
END IF;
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