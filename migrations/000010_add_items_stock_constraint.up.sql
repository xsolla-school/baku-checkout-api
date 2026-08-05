ALTER TABLE items ADD CONSTRAINT check_stock_nonnegative CHECK (stock >= 0);
