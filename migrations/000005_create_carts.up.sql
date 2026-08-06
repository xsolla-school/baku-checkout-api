CREATE TABLE carts (
    user_id INT PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
