CREATE TABLE orders (
                        id SERIAL PRIMARY KEY,
                        user_id INTEGER NOT NULL REFERENCES users(id),
                        total_price INTEGER NOT NULL,
                        status TEXT NOT NULL
);