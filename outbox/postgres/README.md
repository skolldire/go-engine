# outbox/postgres

Enqueue within the business transaction. A separate worker claims and publishes rows. Consumers must tolerate duplicate deliveries. Bind the postgres adapter to an explicit database handle. Apply its versioned schema before calling the store.
