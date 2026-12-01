# SQLite outbox

Use `Schema()` to apply the idempotent schema for the default `outbox` table.
Construct a writer with the same transaction as the business update. Give
the dispatcher a store backed by the writable SQLite pool.

Use a driver supporting `unixepoch('subsec')` and immediate write
transactions, such as the defaults of `database/sqlite`. Immediate
transactions serialize claims before the worker reads pending rows.
[SQLite transactions](https://www.sqlite.org/lang_transaction.html)
[SQLite date and time functions](https://www.sqlite.org/lang_datefunc.html)

The adapter implements the neutral outbox interfaces. It handles database
claims and acknowledgements. The caller supplies the event, broker and retry
policy. For a custom table name, provision a matching schema.
