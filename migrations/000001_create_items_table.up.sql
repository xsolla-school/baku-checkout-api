CREATE TABLE items (
                       id SERIAL PRIMARY KEY,
                       name TEXT NOT NULL,
                       description TEXT,
                       price INTEGER CHECK (price >= 0),
                       stock INTEGER NOT NULL DEFAULT 0 CHECK ( stock>=0 ),
                       category TEXT,
                       created_at TIMESTAMP NOT NULL DEFAULT NOW(),
                       updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_items_price ON items(price);
CREATE INDEX idx_items_name ON items(name);