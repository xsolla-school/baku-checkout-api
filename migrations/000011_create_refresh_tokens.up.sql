CREATE TABLE refresh_tokens (
                                id         BIGSERIAL PRIMARY KEY,
                                user_id    BIGINT NOT NULL REFERENCES users(id),
                                token      TEXT NOT NULL UNIQUE,
                                is_active  BOOLEAN NOT NULL DEFAULT TRUE,
                                created_at TIMESTAMP NOT NULL DEFAULT NOW()
);