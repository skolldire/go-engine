CREATE TABLE idempotency_keys (
    scope_key VARBINARY(256) NOT NULL,
    request_key VARBINARY(256) NOT NULL,
    fingerprint VARBINARY(256) NOT NULL,
    state VARCHAR(16) NOT NULL CHECK (state IN ('in_progress', 'completed', 'uncertain')),
    version BIGINT NOT NULL CHECK (version > 0),
    owner_token VARCHAR(32) CHARACTER SET ascii COLLATE ascii_bin UNIQUE,
    response LONGBLOB,
    expires_us BIGINT NOT NULL,
    PRIMARY KEY (scope_key, request_key)
);
CREATE INDEX idempotency_keys_expiry ON idempotency_keys (state, expires_us);
