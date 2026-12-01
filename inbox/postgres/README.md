# inbox/postgres

Claim the message inside the same transaction as the business write. Commit both before acknowledging the broker. Bind the postgres adapter to an explicit database handle. Apply its versioned schema before calling the store.
