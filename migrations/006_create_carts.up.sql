BEGIN;

CREATE TABLE carts (
                       id                TEXT PRIMARY KEY,
                       user_id           INTEGER NOT NULL UNIQUE,
                       last_activity_at  TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_carts_user_id ON carts (user_id);

COMMIT;
