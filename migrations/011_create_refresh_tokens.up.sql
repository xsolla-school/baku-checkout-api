BEGIN;

CREATE TABLE refresh_tokens (
                                id         SERIAL PRIMARY KEY,
                                user_id    INTEGER NOT NULL REFERENCES users(id),
                                token      TEXT NOT NULL UNIQUE,
                                active     BOOLEAN NOT NULL DEFAULT TRUE,
                                expires_at TIMESTAMP NOT NULL,
                                created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_refresh_tokens_token   ON refresh_tokens (token);
CREATE INDEX idx_refresh_tokens_user_id ON refresh_tokens (user_id);

COMMIT;