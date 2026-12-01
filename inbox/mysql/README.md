# inbox/mysql

Claim the message inside the same transaction as the business write. Commit both before acknowledging the broker. Bind the mysql adapter to an explicit database handle. Apply its versioned schema before calling the store.
