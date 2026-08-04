DROP TRIGGER IF EXISTS trg_update_item_timestamp ON items;
DROP FUNCTION IF EXISTS update_item_timestamp();
DROP PROCEDURE IF EXISTS increase_item_stock(UUID, INT);
DROP FUNCTION IF EXISTS is_item_in_stock(UUID);