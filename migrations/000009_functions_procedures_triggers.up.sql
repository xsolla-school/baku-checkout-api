BEGIN;

--addin g updated_at column to items table if it isnn't there

ALTER TABLE items ADD column IF NOT EXISTS updated_at TIMESTAMP NOT NULL DEFAULT NOW();


-- add function to update updated_at column on update
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

--add trigger to items table to update updated_at column on update
CREATE TRIGGER trigger_update_items_updated_at
    BEFORE UPDATE ON items
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- function to check stock of item
CREATE OR REPLACE FUNCTION check_item_stock(p_item_id INT)
    RETURNS INT AS $$
    DECLARE stock_amount INT;
    BEGIN
        SELECT stock INTO stock_amount FROM items WHERE id = p_item_id;
        RETURN stock_amount;
    END;
    $$ LANGUAGE plpgsql;

-- trigger function to reduce stock on order placement
CREATE OR REPLACE FUNCTION reduce_item_stock_on_order()
RETURNS TRIGGER AS $$
BEGIN
    UPDATE items SET stock = stock - NEW.quantity WHERE id = NEW.item_id;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- trigger to reduce stock on order placement
CREATE TRIGGER trigger_reduce_item_stock_on_order
    BEFORE INSERT ON order_items
    FOR EACH ROW
    EXECUTE FUNCTION reduce_item_stock_on_order();

--procedure to increase item stock
CREATE OR REPLACE PROCEDURE
increase_item_stock(p_item_id INT, p_quantity INT)
AS $$
BEGIN
    UPDATE items SET stock = stock + p_quantity WHERE id = p_item_id;
END;
$$ LANGUAGE plpgsql;

-- trigger function to increase stock on order cancellation
CREATE OR REPLACE FUNCTION increase_item_stock_on_order_cancellation()
RETURNS TRIGGER AS $$
BEGIN
    UPDATE items SET stock = stock + OLD.quantity WHERE id = OLD.item_id;
    RETURN OLD;
END;
$$ LANGUAGE plpgsql;

--trigger to increase stock on order cancellation
CREATE TRIGGER trigger_increase_item_stock_on_order_cancellation
    AFTER UPDATE ON orders
    FOR EACH ROW
    WHEN (OLD.status = 'cancelled' AND NEW.status != 'cancelled')
    EXECUTE FUNCTION increase_item_stock_on_order_cancellation();

-- functionn to auto update timestamp on item changes
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- trigger for auto update timestamp
CREATE TRIGGER trigger_update_items_updated_at
    BEFORE UPDATE ON items
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

COMMIT;