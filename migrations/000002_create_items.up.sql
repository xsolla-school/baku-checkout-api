CREATE TABLE items (
                       id SERIAL PRIMARY KEY,
                       name TEXT NOT NULL,
                       category TEXT NOT NULL,
                       description TEXT,
                       price INTEGER NOT NULL,
                       stock_size INTEGER NOT NULL
                       updated_at TIMESTAMP DEFAULT NOW()
);