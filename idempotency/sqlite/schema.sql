CREATE TABLE IF NOT EXISTS idempotency_keys (
    scope_key BLOB NOT NULL,
    request_key BLOB NOT NULL,
    fingerprint BLOB NOT NULL,
    state TEXT NOT NULL CHECK (state IN ('in_progress', 'completed', 'uncertain')),
    version INTEGER NOT NULL CHECK (version > 0),
    owner_token TEXT UNIQUE,
    response BLOB,
    expires_us INTEGER NOT NULL,
    PRIMARY KEY (scope_key, request_key)
);
CREATE INDEX IF NOT EXISTS idempotency_keys_expiry ON idempotency_keys (state, expires_us);
