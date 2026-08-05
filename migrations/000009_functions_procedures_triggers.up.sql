BEGIN;

CREATE OR REPLACE FUNCTION is_in_stock(p_item_id INT)
    RETURNS BOOLEAN AS $$
DECLARE
    v_stock INT;
BEGIN
    SELECT stock INTO v_stock FROM items WHERE id = p_item_id;
    RETURN v_stock > 0;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE PROCEDURE increase_stock(p_item_id INT, p_amount INT)
    LANGUAGE plpgsql AS $$
BEGIN
    UPDATE items SET stock = stock + p_amount WHERE id = p_item_id;
END;
$$;


ALTER TABLE items ADD COLUMN IF NOT EXISTS updated_at TIMESTAMP NOT NULL DEFAULT NOW();

CREATE OR REPLACE FUNCTION set_updated_at()
    RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_items_updated_at
    BEFORE UPDATE ON items
    FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

COMMIT;