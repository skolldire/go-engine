# Migration

Vector store port is an additive module. Compose it explicitly where the application needs the capability.

## Unreleased

WithNamespace is optional. Reindex into a dedicated namespace before switching readers. Existing unscoped Store calls retain their original keys.
