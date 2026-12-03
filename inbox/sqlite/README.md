# SQLite inbox

Apply `Schema()` to create the default inbox table. Create the store with
the same SQLite transaction as the consumer's business update. Call
`Accept(ctx, consumerID, eventID, fingerprint)` before applying the update.
A duplicate returns false. The same ID with a different fingerprint returns
`inbox.ErrConflict`.

Use a writable pool with immediate transactions, such as the defaults of
`database/sqlite`, and a driver that supports `unixepoch('subsec')`.
Set the retention to cover the application's replay window. The caller
schedules bounded cleanup when needed.
