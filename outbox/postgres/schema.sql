CREATE TABLE outbox (
    event_id BYTEA NOT NULL PRIMARY KEY,
    topic BYTEA NOT NULL,
    event_key BYTEA NOT NULL,
    content_type BYTEA NOT NULL,
    sequence_num DECIMAL(20,0) NOT NULL,
    body BYTEA NOT NULL,
    headers BYTEA NOT NULL,
    state VARCHAR(16) NOT NULL DEFAULT 'pending' CHECK (state IN ('pending', 'acked', 'parked')),
    attempt BIGINT NOT NULL DEFAULT 0,
    owner_token VARCHAR(32) UNIQUE,
    available_us BIGINT NOT NULL,
    lease_until_us BIGINT,
    terminal_us BIGINT,
    last_error VARCHAR(32)
);
CREATE INDEX outbox_pending ON outbox (state, available_us, event_id);
CREATE INDEX outbox_terminal ON outbox (state, terminal_us);
