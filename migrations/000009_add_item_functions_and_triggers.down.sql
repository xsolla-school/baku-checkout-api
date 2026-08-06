BEGIN;

DROP TRIGGER IF EXISTS trg_update_items_timestamp ON items;
DROP FUNCTION IF EXISTS update_items_timestamp();

DROP PROCEDURE IF EXISTS increase_item_stock(INT, INT);
DROP FUNCTION IF EXISTS check_item_in_stock(INT, INT);

ALTER TABLE items
DROP COLUMN IF EXISTS updated_at;

COMMIT;