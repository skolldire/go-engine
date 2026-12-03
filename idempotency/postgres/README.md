# idempotency/postgres

Use the Store port in the same explicit transaction as the protected update. Reuse an idempotency key only for the same request fingerprint. Bind the postgres adapter to an explicit database handle. Apply its versioned schema before calling the store.
