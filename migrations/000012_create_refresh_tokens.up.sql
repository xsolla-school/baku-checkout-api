CREATE TABLE refresh_tokens
(
    id      SERIAL PRIMARY KEY,
    user_id INT                      NOT NULL,
    token   VARCHAR(255) UNIQUE      NOT NULL,
    expiry  TIMESTAMP WITH TIME ZONE NOT NULL,

    FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
);