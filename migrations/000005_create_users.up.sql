BEGIN;

CREATE TABLE IF NOT EXISTS users (
                                     id         SERIAL PRIMARY KEY,
                                     username   VARCHAR(255) UNIQUE NOT NULL,
                                     password   TEXT NOT NULL,
                                     created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

COMMIT;