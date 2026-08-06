BEGIN;

-- timestamp that auto-updates on any item change
ALTER TABLE items ADD COLUMN updated_at TIMESTAMP NOT NULL DEFAULT NOW();

-- generic helper trigger: stamps NEW.updated_at before every UPDATE
CREATE FUNCTION set_updated_at() RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_items_updated_at
BEFORE UPDATE ON items
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- checks whether an item is in stock (at least p_qty available)
CREATE FUNCTION is_item_in_stock(p_item_id INTEGER, p_qty INTEGER DEFAULT 1)
RETURNS BOOLEAN
LANGUAGE plpgsql
AS $$
DECLARE
    v_stock INTEGER;
BEGIN
    SELECT stock INTO v_stock FROM items WHERE id = p_item_id;
    RETURN v_stock IS NOT NULL AND v_stock >= p_qty;
END;
$$;

-- increases an item's stock
CREATE PROCEDURE increase_item_stock(p_item_id INTEGER, p_amount INTEGER)
LANGUAGE plpgsql
AS $$
BEGIN
    IF p_amount <= 0 THEN
        RAISE EXCEPTION 'amount must be positive, got %', p_amount;
    END IF;

    UPDATE items SET stock = stock + p_amount WHERE id = p_item_id;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'item % not found', p_item_id;
    END IF;
END;
$$;

COMMIT;
