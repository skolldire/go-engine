# ADR 0003 — Separate configuration loading from resource construction

## Context

Applications need to combine file, environment and remote values while retaining typed module settings and predictable overrides.

## Decision

Pass each module its typed settings. Provide an optional loader with explicitly ordered sources and a resolver for external values. Decode into seeded defaults and preserve explicit zero and false values. Reject invalid input without partially mutating the destination. Use named instances under the service’s `instances` map.

## Consequences

Module construction works without a configuration loader. Applications select their sources, environment bindings and secret resolution independently. Configuration features that refresh in the background, such as AppConfig, have their own explicit lifecycle.
