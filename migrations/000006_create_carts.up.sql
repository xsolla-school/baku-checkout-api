BEGIN;

CREATE TABLE carts (
                       id               SERIAL PRIMARY KEY,
                       user_id          INTEGER   NOT NULL REFERENCES users(id) ON DELETE CASCADE,
                       last_activity_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_carts_user_id ON carts (user_id);

COMMIT;