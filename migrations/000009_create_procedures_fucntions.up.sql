CREATE OR REPLACE FUNCTION is_item_in_stock(
    p_item_id INT,
    p_quantity INT
)
RETURNS BOOLEAN
AS $$
DECLARE
current_stock INT;
BEGIN
SELECT stock
INTO current_stock
FROM items
WHERE id = p_item_id;

RETURN current_stock >= p_quantity;
END;
$$;

SELECT is_item_in_stock(1, 3);

---------------------------------------------

CREATE OR REPLACE PROCEDURE increase_stock(
    p_item_id INT,
    p_amount INT
)
LANGUAGE plpgsql
AS $$
BEGIN
UPDATE items
SET stock = stock + p_amount
WHERE id = p_item_id;
END;
$$;

CALL increase_stock(1, 10);
---------------------------------------------------------

CREATE OR REPLACE FUNCTION update_timestamp()
    RETURNS TRIGGER
AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$;

CREATE TRIGGER update_items_timestamp
    BEFORE UPDATE
    ON items
    FOR EACH ROW
EXECUTE FUNCTION update_timestamp();



UPDATE items
SET stock = stock + 5
WHERE id = 1;