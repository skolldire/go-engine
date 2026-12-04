# Migration

Durable DynamoDB processing is an additive module. Compose it explicitly where the application needs the capability.

## v0.2.0

Existing state, outbox and inbox rows remain readable. `Create` writes a
creation marker only for newly reserved aggregates. An older aggregate
without a marker can replay creation only when its initial state can
still be verified. Use the options methods to join caller-owned writes to
state, outbox or inbox transactions. Existing `Store` implementations
continue to support the original methods and must implement `Transact`
to support the new methods.
