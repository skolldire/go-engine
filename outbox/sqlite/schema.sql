CREATE TABLE IF NOT EXISTS outbox (
    event_id BLOB NOT NULL PRIMARY KEY,
    topic BLOB NOT NULL,
    event_key BLOB NOT NULL,
    content_type BLOB NOT NULL,
    sequence_num TEXT NOT NULL,
    body BLOB NOT NULL,
    headers BLOB NOT NULL,
    state TEXT NOT NULL DEFAULT 'pending' CHECK (state IN ('pending', 'acked', 'parked')),
    attempt INTEGER NOT NULL DEFAULT 0,
    owner_token TEXT UNIQUE,
    available_us INTEGER NOT NULL,
    lease_until_us INTEGER,
    terminal_us INTEGER,
    last_error TEXT
);
CREATE INDEX IF NOT EXISTS outbox_pending ON outbox (state, available_us, event_id);
CREATE INDEX IF NOT EXISTS outbox_terminal ON outbox (state, terminal_us);
