CREATE
OR REPLACE PROCEDURE increase_item_stock(p_item_id INT, p_amount INT)
LANGUAGE plpgsql
AS $$
BEGIN
    -- Проверяем, чтобы нельзя было передать отрицательное число
    IF
p_amount <= 0 THEN
        RAISE EXCEPTION 'Amount to increase must be greater than zero';
END IF;
    -- Обновляем количество товара на складе, прибавляя p_amount
UPDATE items
SET stock = stock + p_amount
WHERE id = p_item_id;
-- Если товар с таким ID не найден, можно выдать предупреждение
IF
NOT FOUND THEN
        RAISE NOTICE 'Item with ID % not found. Stock was not updated.', p_item_id;
END IF;
END;
$$;