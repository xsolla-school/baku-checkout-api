CREATE TABLE refresh_tokens (
                                id          SERIAL PRIMARY KEY,
                                user_id     INTEGER NOT NULL REFERENCES users(id),
                                token       TEXT NOT NULL UNIQUE,
                                active      BOOLEAN NOT NULL DEFAULT true,
                                created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
                                expires_at  TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_refresh_tokens_token ON refresh_tokens (token);