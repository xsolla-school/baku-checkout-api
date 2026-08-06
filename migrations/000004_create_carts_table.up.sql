CREATE TABLE carts (
                       id TEXT PRIMARY KEY,
                       user_id INT UNIQUE NOT NULL,
                       activity TIMESTAMP NOT NULL
);