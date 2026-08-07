-- +goose Up
INSERT INTO items (name, description, category, price, stock_size) VALUES
    ('Laptop', 'Laptop', 'electronics', 120000, 100),
    ('Mouse', 'Mouse', 'electronics', 2500, 100),
    ('Keyboard', 'Keyboard', 'electronics', 8000, 100);

-- +goose Down
DELETE FROM items WHERE name IN ('Laptop', 'Mouse', 'Keyboard');