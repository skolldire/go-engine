# idempotency

Use the Store port in the same explicit transaction as the protected update. Reuse an idempotency key only for the same request fingerprint.

Adapters are available for PostgreSQL, MySQL and SQLite.

## Behavior notes

Retention is converted to database clock units by rounding up, so a positive duration shorter than one database tick still expires in the future.
