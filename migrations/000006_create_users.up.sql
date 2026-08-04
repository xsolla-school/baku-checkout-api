BEGIN;

CREATE TABLE users (
    id       SERIAL PRIMARY KEY,
    username VARCHAR(50) NOT NULL UNIQUE,
    password VARCHAR(50) NOT NULL
);

CREATE UNIQUE INDEX idx_users_username ON users (username);

INSERT INTO users (username, password)
VALUES ('WalterWhite',      'C10H15N'),
       ('vibeops_engineer', 'claude4life'),
       ('zuckMETA',         'dadada');

ALTER TABLE orders     ADD CONSTRAINT fk_orders_user_id     FOREIGN KEY (user_id) REFERENCES users (id);
ALTER TABLE cart_items ADD CONSTRAINT fk_cart_items_user_id FOREIGN KEY (user_id) REFERENCES users (id);

COMMIT;
