BEGIN;

CREATE TABLE carts (
    id         SERIAL  PRIMARY KEY,
    user_id    INTEGER NOT NULL UNIQUE
);

COMMIT;
