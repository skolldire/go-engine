# Migration to llm

The neutral port is optional. Existing AWS callers can continue using the
original constructors and functions.

| Existing AWS API | Provider-neutral equivalent |
| --- | --- |
| `aws/bedrock.ConverseJSON` | `llm.ConverseJSON(ctx, provider, request)` |
| `aws/bedrock.Request[T]` | `llm.Request[T]` with system, prompt and schema in `llm.Input` |
| `aws/bedrock.ErrInvalidResponse` | `llm.ErrInvalidResponse` when using the port |
| `aws/bedrock.Client` | Inject `llm.Provider` into the application and construct an adapter at assembly |

## v0.4.0

llmtest.CheckStructured checks a deterministic local provider without adding requirements to StructuredProvider.

Opt into independent embedding results, typed tool decoding, response classification and the local chat contract. Existing provider interfaces remain unchanged.

## v0.4.0

Optional routing and retryafter packages provide bounded chat stream fallback and typed header inspection. Existing provider interfaces stay unchanged.
Inspect wrapped causes with errors.Is or errors.As. A zero delay alone is insufficient evidence for immediate fallback. Existing constructors remain available.
