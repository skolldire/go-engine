# ADR 0006 — Expose typed Go APIs for individual AWS services

## Context

Applications should send messages, store files or query data without learning every service’s SDK types, resource identifiers and pagination protocol.

## Decision

Share session configuration through `aws/core` and maintain a separate module per service. Accept resource names where the service can resolve them, expose plain Go values and typed JSON helpers, and map service failures to comparable errors. Provide native SDK access through `Raw()` where applicable. Use service test doubles and qualify integration flows with AWS Emulator.

## Consequences

Applications can select only the AWS capabilities they use. Each service owns its API and migration guide, including cases where a legacy operation has no supported equivalent.
