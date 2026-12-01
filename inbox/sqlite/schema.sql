CREATE TABLE IF NOT EXISTS inbox (
    consumer_key BLOB NOT NULL,
    event_key BLOB NOT NULL,
    fingerprint BLOB NOT NULL,
    owner_token TEXT NOT NULL,
    expires_us INTEGER NOT NULL,
    PRIMARY KEY (consumer_key, event_key)
);
CREATE INDEX IF NOT EXISTS inbox_expiry ON inbox (expires_us);
