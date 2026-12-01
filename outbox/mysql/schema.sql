CREATE TABLE outbox (
    event_id VARBINARY(256) NOT NULL PRIMARY KEY,
    topic LONGBLOB NOT NULL,
    event_key LONGBLOB NOT NULL,
    content_type LONGBLOB NOT NULL,
    sequence_num DECIMAL(20,0) NOT NULL,
    body LONGBLOB NOT NULL,
    headers LONGBLOB NOT NULL,
    state VARCHAR(16) NOT NULL DEFAULT 'pending' CHECK (state IN ('pending', 'acked', 'parked')),
    attempt BIGINT NOT NULL DEFAULT 0,
    owner_token VARCHAR(32) CHARACTER SET ascii COLLATE ascii_bin UNIQUE,
    available_us BIGINT NOT NULL,
    lease_until_us BIGINT,
    terminal_us BIGINT,
    last_error VARCHAR(32)
);
CREATE INDEX outbox_pending ON outbox (state, available_us, event_id);
CREATE INDEX outbox_terminal ON outbox (state, terminal_us);
