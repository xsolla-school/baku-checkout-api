-- +goose Up
-- +goose StatementBegin
CREATE FUNCTION is_item_in_stock(p_item_id INT, p_quantity INT)
RETURNS BOOLEAN AS $$
DECLARE
    current_stock INT;
BEGIN
    SELECT stock_size INTO current_stock
    FROM items
    WHERE id = p_item_id;

    IF current_stock IS NULL THEN
        RETURN FALSE;
    END IF;

    RETURN current_stock >= p_quantity;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION is_item_in_stock(INT, INT);