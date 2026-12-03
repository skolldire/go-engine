# Migration to llm

The neutral port is optional. Existing AWS callers can continue using the
original constructors and functions.

| Existing AWS API | Provider-neutral equivalent |
| --- | --- |
| `aws/bedrock.ConverseJSON` | `llm.ConverseJSON(ctx, provider, request)` |
| `aws/bedrock.Request[T]` | `llm.Request[T]` with system, prompt and schema in `llm.Input` |
| `aws/bedrock.ErrInvalidResponse` | `llm.ErrInvalidResponse` when using the port |
| `aws/bedrock.Client` | Inject `llm.Provider` into the application and construct an adapter at assembly |
