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
