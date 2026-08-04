CREATE TABLE carts (
                       user_id INTEGER PRIMARY KEY REFERENCES users(id),
                       updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);