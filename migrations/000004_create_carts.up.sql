BEGIN;

CREATE TABLE carts
(
    id            SERIAL PRIMARY KEY,
    user_id       INTEGER     NOT NULL UNIQUE,
    last_activity TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_carts_last_activity ON carts (last_activity);

COMMIT;
