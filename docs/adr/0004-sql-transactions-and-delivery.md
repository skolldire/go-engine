# ADR 0004 — Own transactions explicitly and deliver durable events after commit

## Context

A business write and its event must agree even when a database commit or a broker publish fails and the caller retries.

## Decision

Support PostgreSQL, MySQL, MariaDB and SQLite with atomic operations and context-cancelable transactions. Pass the transaction to collaborators explicitly and apply schemas separately. Persist outbox events in the same transaction as the business change. The relay publishes leased events after commit, using database time for lease fencing. Use inbox stores to deduplicate delivery and idempotency stores to replay request results.

## Consequences

A relay can publish successfully before it records acknowledgement. Consumers must tolerate redelivery. Reconcile uncertain commit outcomes before reissuing writes.
