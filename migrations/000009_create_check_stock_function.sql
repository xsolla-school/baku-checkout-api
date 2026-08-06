CREATE OR REPLACE FUNCTION check_item_stock(p_item_id INT)
    RETURNS BOOLEAN AS $$
DECLARE
    v_stock INTEGER;
BEGIN
    SELECT stock INTO v_stock
    FROM items
    WHERE id = p_item_id;

    -- Returns TRUE if stock > 0, FALSE if 0 or NULL (item not found)
    RETURN COALESCE(v_stock > 0, FALSE);
END;
$$ LANGUAGE plpgsql;
