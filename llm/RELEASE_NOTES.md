# v0.4.0

retryafter.Inspect returns Invalid for multiple hint occurrences across the entire error tree, including equal or repeated hints. A single marker retains its state among ordinary errors.

Routing requires a single throttle with an explicit zero or expired hint. Invalid input, multiple causes and nested throttles stop fallback.

Optional routing and retryafter packages provide bounded chat stream fallback and typed header inspection. Existing provider interfaces stay unchanged.

# v0.3.0

llmtest.CheckStructured checks a deterministic local provider without adding requirements to StructuredProvider.

Opt into independent embedding results, typed tool decoding, response classification and the local chat contract. Existing provider interfaces remain unchanged.

# v0.2.0

Add typed structured results with usage, turn-based tool calls and multimodal input, and extend llmtest.

# v0.1.0

Adds a provider-neutral conversation port and typed JSON response validation.

Adds multi-turn text chat, streaming, token usage, throttling and batch embeddings.
The llmtest package supplies a recording fake for application tests.
