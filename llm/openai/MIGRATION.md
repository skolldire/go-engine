# Adopting llm/openai

For an application already using the [neutral port](../MIGRATION.md), construct
`openai.New(cfg, deps)` at assembly and inject the returned provider. Set the
complete Chat Completions endpoint, model or deployment, and a credential
callback for the target service.

## Unreleased

The local fixtures run the shared chat, embedding and structured contracts. No runtime changes.
