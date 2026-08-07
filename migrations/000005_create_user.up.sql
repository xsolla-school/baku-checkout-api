BEGIN;

CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(15) NOT NULL UNIQUE,
    password VARCHAR(20) NOT NULL
);

CREATE INDEX idx_user_id ON users (id);

COMMIT;
