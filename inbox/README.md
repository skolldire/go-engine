# inbox

Claim the message inside the same transaction as the business write. Commit both before acknowledging the broker.

Adapters are available for PostgreSQL, MySQL and SQLite.

## Trace propagation

Extract transport trace context before calling the inbox or opening the processing transaction. Keep propagation metadata out of the stable event digest.
