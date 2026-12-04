# ADR 0007 — Version and qualify each module independently

## Context

Modules have different dependency graphs and can reach a release-ready state at different times.

## Decision

Record tracks and approved versions in `modules.tsv`. Publish dependencies before their consumers. Check module behavior, compatibility and standalone consumers before publication. Verify consumption again using the published tag. Follow [the release policy](../../RELEASING.md) for approval and tag ordering.

## Consequences

The status of one module does not imply release readiness for another. Public compatibility and Go toolchain requirements are documented in [Compatibility](../../COMPATIBILITY.md).
