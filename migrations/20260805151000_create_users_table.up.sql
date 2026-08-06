CREATE TABLE  users (
                                      id BIGSERIAL PRIMARY KEY,
                                     email VARCHAR(255) NOT NULL,
    password BYTEA NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    UNIQUE (email)
    );

ALTER TABLE orders
    ADD CONSTRAINT fk_orders_user
        FOREIGN KEY (user_id)
            REFERENCES users(id)
            ON DELETE CASCADE;

CREATE INDEX idx_email_hash ON users (email, password);
