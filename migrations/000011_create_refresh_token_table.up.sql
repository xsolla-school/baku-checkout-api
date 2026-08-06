BEGIN;

CREATE TABLE IF NOT EXISTS refresh_tokens
(
    id SERIAL PRIMARY KEY,
    -- ON DELETE CASCADE удалить все токены юзера если удалить самого юзера
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_value VARCHAR(255) NOT NULL UNIQUE,
    is_active BOOLEAN NOT NULL DEFAULT true,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_refresh_tokens_value ON refresh_tokens(token_value);

COMMIT;