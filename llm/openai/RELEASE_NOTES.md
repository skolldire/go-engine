# v0.2.4

Rate limits use the shared Retry-After parser. A present standard header takes precedence over retry-after-ms, including malformed or repeated values.

# v0.2.3

The local fixtures run the shared chat, embedding and structured contracts. No runtime changes.

# v0.2.0

Add structured metadata, multimodal turns and streaming tool arguments for compatible endpoints.

# v0.1.0

Adds a Chat Completions provider for OpenAI-compatible endpoints.

Adds text chat, SSE streaming with usage, HTTP 429 retry metadata and batched embeddings.
