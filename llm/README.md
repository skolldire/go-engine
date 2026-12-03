# llm

Provider-neutral, typed JSON conversations for Go. Import
`github.com/skolldire/go-engine/llm` in application code. Construct
[OpenAI-compatible](openai/README.md) or [Bedrock](bedrock/README.md) providers
at the composition root and inject an `llm.Provider`.

```go
type Reply struct {
    Category string `json:"category"`
}

reply, err := llm.ConverseJSON(ctx, provider, llm.Request[Reply]{
    Input: llm.Input{
        Prompt: "Classify a duplicate charge.",
        Schema: []byte(`{"type":"object","properties":{"category":{"type":"string","enum":["billing","other"]}},"required":["category"],"additionalProperties":false}`),
    },
    Validate: func(reply Reply) error {
        if reply.Category != "billing" && reply.Category != "other" {
            return errors.New("unknown category")
        }
        return nil
    },
})
```

`Input` separates the system instruction, user prompt and response schema.
`ConverseJSON` bounds the input and output, requires a single JSON object,
rejects unknown struct fields and invokes the caller's validator. The schema
guides the provider. Application validation checks required values and business
rules in Go. Use `errors.Is` with `ErrInvalidInput` or `ErrInvalidResponse`.
Validator errors remain available in the error chain. Transport errors are
returned by the selected provider.

Use `ProviderFunc` to supply a deterministic response in unit tests or to
decorate a provider. See the [minimal](../examples/standalone/llm/minimal) and
[composed](../examples/standalone/llm/composed) examples.

## Text conversations

Inject `llm.ChatProvider` when a use case needs text and conversation history.
Both the OpenAI-compatible and Bedrock adapters implement it. The caller owns
the history and supplies it on each call.

```go
request := llm.ChatRequest{Messages: []llm.Message{
    {Role: llm.RoleSystem, Text: "Answer briefly."},
    {Role: llm.RoleUser, Text: "How do I update my address?"},
    {Role: llm.RoleAssistant, Text: "Open the profile settings."},
    {Role: llm.RoleUser, Text: "Where are those settings?"},
}, MaxTokens: 200}

summary, err := provider.Stream(ctx, request, func(delta string) error {
    return writeChunk(delta)
})
```

Use `Chat` for a complete response and `Stream` for text deltas. The stream
callback runs synchronously and returning an error stops delivery. Cancel the
context to stop waiting for data. Use `Summary.Usage` for provider-reported
input, output and total tokens. A nil pointer means usage was unavailable.
Set `Temperature` to a pointer to explicitly request zero. A zero `MaxTokens`
uses the adapter or provider default.

Use `errors.Is(err, llm.ErrThrottled)` to identify a rate limit and
`errors.As` with `*llm.ThrottleError` for the retry delay when available.
Decide whether to retry in application code. A stream may already have emitted
text when it fails.

## Embeddings and test doubles

Inject `llm.Embedder` and pass a batch using
`llm.EmbeddingRequest{Texts: texts}`. The response preserves input order.
Use the same model and dimensions for indexing and querying an index.

Use [llmtest](llmtest/provider.go) for fixed structured replies, text streams
and embeddings. `Calls()` records the submitted prompts and conversation
history for assertions.
