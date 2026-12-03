# Migration

This is a new dialect. Apply the SQLite schema and append events using a
writer scoped to the same transaction as the application write. Dispatch
using the same outbox port and a SQLite worker store.
