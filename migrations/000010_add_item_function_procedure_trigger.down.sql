BEGIN;

DROP TRIGGER IF EXISTS trg_items_updated_at ON items;
DROP FUNCTION IF EXISTS set_items_updated_at();
DROP PROCEDURE IF EXISTS increase_item_stock(INT, INT);
DROP FUNCTION IF EXISTS is_item_in_stock(INT, INT);

ALTER TABLE items
DROP COLUMN IF EXISTS updated_at;

COMMIT;
