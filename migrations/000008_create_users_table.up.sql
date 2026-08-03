BEGIN;

CREATE TABLE users
(
    id         SERIAL PRIMARY KEY,
    username   VARCHAR(50) UNIQUE,
    password   VARCHAR(255),
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);


COMMIT;
