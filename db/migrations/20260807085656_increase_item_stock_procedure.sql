-- +goose Up
-- +goose StatementBegin
CREATE PROCEDURE increase_item_stock(p_item_id INT, p_amount INT)
LANGUAGE plpgsql
AS $$
BEGIN
    IF p_amount <= 0 THEN
        RAISE EXCEPTION 'amount to increase must be positive, got %', p_amount;
    END IF;

    UPDATE items
    SET stock_size = stock_size + p_amount
    WHERE id = p_item_id;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'item % does not exist', p_item_id;
    END IF;
END;
$$;
-- +goose StatementEnd

-- +goose Down
DROP PROCEDURE increase_item_stock(INT, INT);