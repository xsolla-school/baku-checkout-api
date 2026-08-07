BEGIN;

ALTER TABLE items ADD COLUMN updated_at TIMESTAMP NOT NULL DEFAULT NOW();

CREATE OR REPLACE FUNCTION is_item_in_stock(p_item_id INTEGER, p_quantity INTEGER)
RETURNS BOOLEAN AS $$
DECLARE
v_stock INTEGER;


BEGIN
SELECT stock_size INTO v_stock FROM items WHERE id = p_item_id;
IF NOT FOUND THEN
        RETURN FALSE;
END IF;
RETURN v_stock >= p_quantity;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE PROCEDURE increase_item_stock(p_item_id INTEGER, p_amount INTEGER)
LANGUAGE plpgsql AS $$
BEGIN
UPDATE items SET stock_size = stock_size + p_amount WHERE id = p_item_id;
END;
$$;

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