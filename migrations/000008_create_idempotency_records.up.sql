BEGIN;

CREATE TABLE idempotency_records (
                                     user_id     BIGINT       NOT NULL,
                                     key         VARCHAR(255) NOT NULL,
                                     status_code INTEGER      NOT NULL,
                                     body        JSONB        NOT NULL,
                                     created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),

                                     PRIMARY KEY (user_id, key)
);

CREATE INDEX idx_idempotency_created_at ON idempotency_records (created_at);

COMMIT;