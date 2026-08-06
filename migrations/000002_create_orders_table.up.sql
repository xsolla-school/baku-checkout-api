CREATE TABLE orders (
                        id SERIAL PRIMARY KEY,
                        user_id INT NOT NULL,
                        total_price INT NOT NULL check ( total_price>=0 ),
                        status VARCHAR(50) NOT NULL
);
--  SELECT order from Orders where user_id=jsdcgj