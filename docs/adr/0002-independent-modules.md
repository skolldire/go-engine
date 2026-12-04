# ADR 0002 — Compose independent modules using typed dependencies

## Context

Applications use different subsets of go-engine. Bundling every adapter into one runtime would require unrelated SDK dependencies and couple tool lifecycle to application assembly.

## Decision

Give each library module its own go.mod. Keep the repository root as a workspace and put the optional builder in `engine`. Keep adapter dependencies pointed toward their base ports or narrowly defined contracts. Applications inject dependencies by hand. Providers decode named instances and return typed resources. Presets compose selected modules, and the caller registers resources in a LIFO `engine.Stack`.

## Consequences

Tools can be used independently. Applications own dependency selection and shutdown order. The module catalog records and validates dependency boundaries.
