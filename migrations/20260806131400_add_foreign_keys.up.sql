ALTER TABLE orders
    ADD CONSTRAINT fk_orders_user
        FOREIGN KEY (user_id)
            REFERENCES users(id)
            ON DELETE CASCADE;

ALTER TABLE order_items
    ADD CONSTRAINT fk_order_items_item
        FOREIGN KEY (item_id)
            REFERENCES items(id)
            ON DELETE RESTRICT;