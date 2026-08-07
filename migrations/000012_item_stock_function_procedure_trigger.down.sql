DROP TRIGGER IF EXISTS trg_items_set_updated_at ON items;
DROP FUNCTION IF EXISTS set_updated_at();
ALTER TABLE items DROP COLUMN IF EXISTS updated_at;
DROP PROCEDURE IF EXISTS increase_item_stock(INTEGER, INTEGER);
DROP FUNCTION IF EXISTS is_item_in_stock(INTEGER, INTEGER);
