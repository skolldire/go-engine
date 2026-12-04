# ADR 0005 — Compose retry policy and telemetry around I/O

## Context

Outbound retries, admission control and instrumentation must share the caller’s operation context and avoid multiplying attempts.

## Decision

Let the caller choose the retry budget and classifier. Compose policies and tracing through middleware. Use slog for logging and injected propagation for messaging. The general resilience module has an explicit dependency on retry to preserve its classifier, timing and budget contract. Circuit breakers and rate limiters remain injected.

## Consequences

Apps can add observability to selected operations and preserve trace context across broker boundaries. Adapters surface the facts needed to stop, retry or reconcile.
