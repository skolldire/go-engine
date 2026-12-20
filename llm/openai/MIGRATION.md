# Adopting llm/openai

For an application already using the [neutral port](../MIGRATION.md), construct
`openai.New(cfg, deps)` at assembly and inject the returned provider. Set the
complete Chat Completions endpoint, model or deployment, and a credential
callback for the target service.

## v0.2.4

The local fixtures run the shared chat, embedding and structured contracts. No runtime changes.

## v0.2.4

Rate limits use the shared Retry-After parser. A present standard header takes precedence over retry-after-ms, including malformed or repeated values.
Inspect wrapped causes with errors.Is or errors.As. A zero delay alone is insufficient evidence for immediate fallback. Existing constructors remain available.
