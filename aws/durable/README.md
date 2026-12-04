# Durable DynamoDB processing

Use a DynamoDB table with string `PK` and `SK`. Existing aggregate rows use
`state`, `outbox#…` and `inbox#…`. `Create` reserves state at version one
and writes a separate `durable#create` fingerprint marker. Keep the marker
for as long as creation requests can replay. Repeating an identical
creation returns `AlreadyExists`; a changed request returns
`ErrCreateConflict`. The fingerprint includes the original state bytes
and ordered application actions.

`Create`, `StageWithOptions` and `ApplyOnceWithOptions` accept caller-owned
`table.Action` values through `WriteOptions.Additional`. Use application
sort keys such as `app#total`. The state, marker or event, and all additional
writes commit in one transaction. DynamoDB permits 100 actions total.
Creation, staging and inbox processing each use two reserved actions.
`WriteError` identifies a failed state, marker, event or additional
condition and includes the index for an additional action.

Use `ApplyOnceWithOptions` to update a projection or increment a total in
the same transaction that commits state and records an inbox marker. A
redelivery of the same logical event does not increment the total again.
The inbox protects DynamoDB effects. The caller must manage retries of
external effects separately.

`DispatchPage` accepts one aggregate and an `outbox.Publisher`. Delivery
is at least once because publishing and acknowledging are separate
operations. The application schedules aggregate discovery and retention.
Use `tabletest.New` to exercise the same durable operations in memory.
