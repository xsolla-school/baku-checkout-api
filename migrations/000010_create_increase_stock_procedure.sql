CREATE OR REPLACE PROCEDURE increase_item_stock(p_item_id INT, p_amount INT)
    LANGUAGE plpgsql AS $$
BEGIN
    UPDATE items
    SET stock = stock + p_amount
    WHERE id = p_item_id;

    IF NOT FOUND THEN
        RAISE NOTICE 'Item with ID % does not exist.', p_item_id;
    END IF;
END;
$$;

CALL increase_item_stock(1, 50);