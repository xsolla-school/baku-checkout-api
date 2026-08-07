BEGIN;

-- bcrypt hashes require about 60 characters.
ALTER TABLE users
ALTER COLUMN password TYPE VARCHAR(255);

CREATE TABLE refresh_tokens (
id         BIGSERIAL PRIMARY KEY,
user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
token_hash BYTEA NOT NULL UNIQUE,
active     BOOLEAN NOT NULL DEFAULT TRUE,
expires_at TIMESTAMPTZ NOT NULL,
created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
revoked_at TIMESTAMPTZ
);

CREATE INDEX idx_refresh_tokens_user_active
ON refresh_tokens (user_id, active);

CREATE INDEX idx_refresh_tokens_expires_at
ON refresh_tokens (expires_at);

COMMIT;