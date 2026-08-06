BEGIN;

CREATE TABLE refresh_tokens (
    id          SERIAL PRIMARY KEY,
    family_id   INTEGER NOT NULL,
    user_id     INTEGER NOT NULL REFERENCES users (id),
    token_hash  CHAR(64) NOT NULL UNIQUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at  TIMESTAMPTZ NOT NULL,
    used_at     TIMESTAMPTZ,
    revoked_at  TIMESTAMPTZ
);

CREATE INDEX idx_refresh_tokens_token_hash  ON refresh_tokens (token_hash);
CREATE INDEX idx_refresh_tokens_user_id     ON refresh_tokens (user_id);
CREATE INDEX idx_refresh_tokens_family_id   ON refresh_tokens (family_id);

COMMIT;
