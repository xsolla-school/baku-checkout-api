CREATE TABLE refresh_tokens (
                                id SERIAL PRIMARY KEY,
                                token_value TEXT NOT NULL UNIQUE,
                                user_id INTEGER NOT NULL REFERENCES users(id),
                                is_active BOOLEAN NOT NULL DEFAULT TRUE
);