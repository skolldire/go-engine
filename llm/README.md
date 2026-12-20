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

## Structured metadata and advanced turns

Use `ConverseJSONWithUsage` with a `StructuredProvider` for the validated Go
value and reported model, stop reason and usage. A nil usage means the
provider did not report counts. `GenerationOptions` distinguishes omitted
options from explicit zero. The JSON Schema is compiled locally with
external schema locations disabled. The original `ConverseJSON` entry point
retains its existing contract.

Use `TurnProvider` for multi-part turns and tool requests. A tool schema
validates argument objects before the complete tool call is returned.
An optional local validator can impose extra application requirements.
Streaming argument fragments are provisional. Execute an action only after
validating and authorizing its complete returned call. In the next request,
send the assistant call and its tool result with the original ID.

## Handling outcomes

Use `ConverseJSONWithUsage` when the result must satisfy a local schema.
A joined error may match both `ErrInvalidResponse` and a terminal reason.
`IsCorrectableResponse(err)` excludes known refusals, filtering, truncation,
invalid requests, unsupported options, cancellation, timeouts and throttling.
It cannot infer the meaning of an application validator error. Check your
policy, remaining budget and any external effects before requesting correction.
Never send a filtered prompt to another destination to bypass the filter.

`EmbedIndividually(ctx, provider, req)` splits a validated request into
sequential single-text calls. Inspect both the batch error and each item's
Err. The Index refers to the original input. A failed item can be submitted
separately under application policy. Persist successes before redelivery.
Each item can incur a separate charge. Use Embed for native batching.
Missing Usage stays nil.

After checking the complete turn, decode a finished call with
`llm.DecodeToolArguments[Query](tool, call)`. Keep validators pure because
decoding validates again. Never execute streamed argument fragments.
Bind approval to the authenticated principal, tool version and exact arguments.
Record intent before dispatch and reconcile uncertain outcomes with the target.

Provider authors can call `llmtest.CheckChat(t, localProvider, request, want)`
with a deterministic fixture to check text, streaming, early exit and cancellation.
See the Bedrock and OpenAI chat tests. This helper makes multiple calls.

`llmtest.CheckEmbeddings(t, localProvider, request, want)` compares the
ordered batch with fixed expected vectors and checks cancellation. Use a
deterministic local fixture. The function does not print input text or vectors.

`llmtest.CheckStructured(t, fixture, request, options)` verifies a valid
typed result, rejection by the application validator and cancellation.
It returns the first summary for optional metadata assertions. Use local
fixtures only. The helper performs multiple calls. For quality comparisons
use a held-out dataset and application scoring, as demonstrated in the
[paired evaluation example](../examples/standalone/llm/composed/evaluation_test.go).

## Throttling and controlled stream fallback

Use `retryafter.Inspect(err)` from the optional `llm/retryafter` package.
A zero duration alone cannot distinguish a missing header from an explicit
zero. Only Immediate and Expired allow a new admission check. Pending
reports a duration, Overflow saturates it, and Missing or Invalid require a
separate decision. Adapters never sleep on this hint.

Inspect walks the concrete error tree through both Unwrap signatures.
Without a marker it returns Missing. A single marker keeps its state even
among ordinary errors. Two occurrences return Invalid in either order,
including repeated references to the same marker. Custom As projections
cannot create evidence. Wrap the original error with %w to preserve it.

```go
now := time.Unix(1700000000, 0).UTC()
zero := retryafter.Throttle(http.Header{"Retry-After": {"0"}}, false, now, nil)
wait := retryafter.Throttle(http.Header{"Retry-After": {"3"}}, false, now, nil)
fmt.Println(retryafter.Inspect(errors.Join(zero, wait))) // invalid
fmt.Println(retryafter.Inspect(errors.Join(wait, zero))) // invalid

blocked := errors.Join(zero, llm.ErrInvalidInput)
fmt.Println(retryafter.Inspect(blocked)) // zero
// routing.Stream still blocks fallback because the request is invalid.
```

The state describes timing only. A caller must never use it alone to resend.

`routing.Stream` accepts a context with deadline, a valid chat request,
unique destinations, a positive total attempt limit, a mandatory admission
callback and a chunk callback. Check authorization, residency, controls,
outstanding effects and reserve shared capacity on every admission. Give
aliases of one destination the same ID. The limit counts adapter calls.
Instrument the transport separately for SDK attempts. Never install a second
retry loop around a visible stream. Count positive reported usage once per
attempt. Keep absent usage unknown until external reconciliation.

See the [consumer](../examples/standalone/llm/composed/routing.go) and
[Bedrock configuration example](../examples/assembled-app/model_reload_test.go).
