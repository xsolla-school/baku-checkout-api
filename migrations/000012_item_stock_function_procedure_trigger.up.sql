BEGIN;

-- Homework 7a: FUNCTION - checks whether an item has at least the
-- requested quantity in stock. Functions return a value and can be used
-- directly inside SELECT/WHERE clauses, which is what a boolean
-- availability check is for.
CREATE OR REPLACE FUNCTION is_item_in_stock(p_item_id INTEGER, p_quantity INTEGER DEFAULT 1)
RETURNS BOOLEAN AS $$
DECLARE
    v_stock INTEGER;
BEGIN
    SELECT stock INTO v_stock FROM items WHERE id = p_item_id;

    IF NOT FOUND THEN
        RETURN FALSE; -- item doesn't exist
    END IF;

    RETURN v_stock >= p_quantity;
END;
$$ LANGUAGE plpgsql STABLE;

-- Usage:
--   SELECT is_item_in_stock(1);        -- at least 1 in stock?
--   SELECT is_item_in_stock(1, 5);     -- at least 5 in stock?
--   SELECT * FROM items WHERE is_item_in_stock(id);

-- Homework 7b: PROCEDURE - increases an item's stock by a given amount.
-- Unlike a function, a procedure doesn't return a value and is invoked
-- with CALL; it's the natural fit here because "restock this item" is an
-- action/side effect, not a value to compute. Procedures can also manage
-- their own transactions (COMMIT/ROLLBACK inside the body), which
-- functions cannot - useful for multi-step restock workflows later.
CREATE OR REPLACE PROCEDURE increase_item_stock(p_item_id INTEGER, p_amount INTEGER)
LANGUAGE plpgsql AS $$
BEGIN
    IF p_amount <= 0 THEN
        RAISE EXCEPTION 'restock amount must be positive, got %', p_amount;
    END IF;

    UPDATE items SET stock = stock + p_amount WHERE id = p_item_id;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'item % not found', p_item_id;
    END IF;
END;
$$;

-- Usage:
--   CALL increase_item_stock(1, 20);  -- add 20 units to item 1's stock

-- Homework 7c: TRIGGER - automatically bumps items.updated_at whenever a
-- row changes, so callers never have to remember to set it themselves
-- (and can't forget to, or set it wrong).
ALTER TABLE items ADD COLUMN IF NOT EXISTS updated_at TIMESTAMP NOT NULL DEFAULT NOW();

CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at := NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_items_set_updated_at ON items;
CREATE TRIGGER trg_items_set_updated_at
    BEFORE UPDATE ON items
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();

-- Try it:
--   UPDATE items SET stock = stock - 1 WHERE id = 1;
--   SELECT id, stock, updated_at FROM items WHERE id = 1; -- updated_at just changed

COMMIT;
