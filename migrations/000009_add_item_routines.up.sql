BEGIN;

ALTER TABLE items
    ADD COLUMN updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();

CREATE FUNCTION is_in_stock(item_id INTEGER, quantity INTEGER)
    RETURNS BOOLEAN
    LANGUAGE sql
    STABLE
AS
$$
SELECT EXISTS (SELECT 1 FROM items WHERE id = item_id AND stock >= quantity);
$$;

CREATE PROCEDURE increase_stock(item_id INTEGER, quantity INTEGER)
    LANGUAGE sql
AS
$$
UPDATE items SET stock = stock + quantity WHERE id = item_id;
$$;

CREATE FUNCTION set_updated_at()
    RETURNS TRIGGER
    LANGUAGE plpgsql
AS
$$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$;

CREATE TRIGGER items_set_updated_at
    BEFORE UPDATE ON items
    FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

COMMIT;
