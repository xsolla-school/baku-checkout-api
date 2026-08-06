BEGIN;

ALTER TABLE items
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ DEFAULT NOW() NOT NULL;

CREATE OR REPLACE FUNCTION check_item_in_stock(
    p_item_id INT,
    p_req_quantity INT DEFAULT 1
)
    RETURNS BOOLEAN
    LANGUAGE plpgsql
AS $$
DECLARE
    v_current_stock INT;
BEGIN
    SELECT stock INTO v_current_stock
    FROM items
    WHERE id = p_item_id;

    IF v_current_stock IS NULL OR v_current_stock < p_req_quantity THEN
        RETURN FALSE;
    END IF;

    RETURN TRUE;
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
        RAISE EXCEPTION 'Amount must be greater than 0: %', p_amount;
    END IF;

    UPDATE items
    SET stock = stock + p_amount
    WHERE id = p_item_id;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'Item with ID % not found', p_item_id;
    END IF;
END;
$$;

CREATE OR REPLACE FUNCTION update_items_timestamp()
    RETURNS TRIGGER
    LANGUAGE plpgsql
AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$;

CREATE TRIGGER trg_update_items_timestamp
    BEFORE UPDATE ON items
    FOR EACH ROW
EXECUTE FUNCTION update_items_timestamp();

COMMIT;