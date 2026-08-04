CREATE OR REPLACE FUNCTION is_item_in_stock(p_item_id INT)
RETURNS BOOLEAN AS $$
DECLARE
current_stock INT;
BEGIN
    -- считываем количество товара со склада в переменную current_stock
SELECT stock INTO current_stock
FROM items
WHERE id = p_item_id;

-- если товара с таким айди нет возвращаем false
IF NOT FOUND THEN
        RETURN FALSE;
END IF;

RETURN current_stock > 0;
END;
$$ LANGUAGE plpgsql;