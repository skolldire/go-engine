CREATE TABLE inbox (
    consumer_key BYTEA NOT NULL,
    event_key BYTEA NOT NULL,
    fingerprint BYTEA NOT NULL,
    owner_token VARCHAR(32) NOT NULL,
    expires_us BIGINT NOT NULL,
    PRIMARY KEY (consumer_key, event_key)
);
CREATE INDEX inbox_expiry ON inbox (expires_us);
