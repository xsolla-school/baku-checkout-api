CREATE TABLE idempotency_keys (
                                  key             TEXT PRIMARY KEY,
                                  request_hash    TEXT NOT NULL,
                                  status          TEXT NOT NULL DEFAULT 'processing'
                                      CHECK (status IN ('processing', 'completed')),
                                  response_body   JSONB,
                                  status_code     INTEGER,
                                  created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
                                  expires_at      TIMESTAMPTZ NOT NULL DEFAULT (now() + interval '24 hours')
);

CREATE INDEX idx_idempotency_keys_expires_at ON idempotency_keys (expires_at);