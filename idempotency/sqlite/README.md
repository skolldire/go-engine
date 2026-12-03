# SQLite idempotency

Apply `Schema()` for the default table. Bind the store to the same
transaction that performs a business change. Claim the key and fingerprint,
then complete the claim with the response before committing. A completed
claim returns the stored response. A changed fingerprint yields
`idempotency.ErrConflict`.

Use an SQLite driver that supports `unixepoch('subsec')` and a writable
pool with immediate transactions, such as the defaults of `database/sqlite`.
By default, completed records become eligible for cleanup after 24 hours
and responses are limited to 64 KiB. The caller schedules bounded cleanup.
