BEGIN;

CREATE TABLE idempotency_keys (
                                  key         TEXT PRIMARY KEY,
                                  status_code INTEGER   NOT NULL,
                                  body        BYTEA     NOT NULL,
                                  body_hash   TEXT      NOT NULL,
                                  expires_at  TIMESTAMP NOT NULL
);

CREATE INDEX idx_idempotency_keys_expires_at ON idempotency_keys (expires_at);

COMMIT;