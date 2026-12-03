CREATE TABLE inbox (
    consumer_key VARBINARY(256) NOT NULL,
    event_key VARBINARY(256) NOT NULL,
    fingerprint VARBINARY(256) NOT NULL,
    owner_token VARCHAR(32) NOT NULL,
    expires_us BIGINT NOT NULL,
    PRIMARY KEY (consumer_key, event_key)
);
CREATE INDEX inbox_expiry ON inbox (expires_us);
