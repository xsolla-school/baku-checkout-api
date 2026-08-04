BEGIN;

CREATE TABLE users (
    id         SERIAL       PRIMARY KEY,
    username   VARCHAR(255) NOT NULL UNIQUE,
    password   TEXT         NOT NULL,
    created_at TIMESTAMP    NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_users_username ON users (username);

COMMIT;
