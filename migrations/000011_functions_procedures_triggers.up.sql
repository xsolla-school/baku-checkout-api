CREATE OR REPLACE FUNCTION check_item_in_stock (item_id INTEGER)
RETURNS BOOLEAN
AS $$
    SELECT EXISTS(
        SELECT 1 FROM items WHERE id = item_id AND stock > 0
    );
$$ LANGUAGE SQL;

CREATE OR REPLACE PROCEDURE increase_item_stock (item_id INTEGER, to_add INTEGER)
LANGUAGE SQL
AS $$
    UPDATE items SET stock = stock + to_add WHERE id = item_id;
$$;

CREATE OR REPLACE FUNCTION update_item_modified_at ()
RETURNS TRIGGER AS $$
    BEGIN
        NEW.modified_at := now();
        RETURN NEW;
    END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE TRIGGER item_update
    BEFORE UPDATE ON items
    FOR EACH ROW
    WHEN (NEW IS DISTINCT FROM OLD)
    EXECUTE FUNCTION update_item_modified_at();
