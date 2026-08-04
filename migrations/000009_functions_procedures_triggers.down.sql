BEGIN;
--manually check later to make sure auto complete didn't mess up
DROP TRIGGER IF EXISTS trigger_increase_item_stock_on_order_cancellation ON orders;
DROP TRIGGER IF EXISTS trigger_reduce_item_stock_on_order ON order_items;
DROP TRIGGER IF EXISTS trigger_update_items_updated_at ON items;
DROP FUNCTION IF EXISTS increase_item_stock_on_order_cancellation();
DROP FUNCTION IF EXISTS reduce_item_stock_on_order();
DROP FUNCTION IF EXISTS update_updated_at_column();
DROP PROCEDURE IF EXISTS increase_item_stock(INT, INT);


COMMIT;