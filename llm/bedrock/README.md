# llm/bedrock

Adapts a configured [AWS Bedrock](../../aws/bedrock/README.md) client to
the [llm](../README.md) port. Keep the AWS session, model and inference settings
in the native adapter and wrap the client at assembly.

```go
provider, err := bedrock.New(awsClient)
```

Inject `provider` into the application and call `llm.ConverseJSON`. Bedrock
returns JSON using a result tool; the adapter reads the tool arguments. The
neutral port decodes those arguments into the application type and runs its
validator. Use a model with Converse tool support.

See the [minimal](../../examples/standalone/llm/bedrock/minimal) and
[composed](../../examples/standalone/llm/bedrock/composed) examples. The
integration test requires `GO_ENGINE_AWS_EMULATOR_ENDPOINT` and test credentials.

`Chat` and `Stream` use Bedrock Converse and ConverseStream. Select a model
with support for both operations when streaming is needed. Text and provider
metadata are returned through the neutral port, including final token usage if
reported. Use a Titan Text Embeddings V2 client for `llm.Embedder`. The adapter
invokes Titan once per input in order and aggregates reported token counts.

`ConverseStructured` preserves the structured response and returns Bedrock
completion metadata. `CompleteTurn` and `StreamTurn` support application
tool requests and inline JPEG, PNG, GIF, WebP and PDF inputs for compatible
models. Documents require an accompanying text part. The adapter supplies
a neutral document name and rejects URL references. A zero output budget
is rejected explicitly. A batch of N Titan embeddings invokes the model
N times in order. Any failure rejects the logical batch.

## Policy boundaries

Chat and Stream delegate to the AWS text adapter. CompleteTurn and
StreamTurn use the native runtime client with the session timeout and
bypass session middleware. Apply mandatory checks above all ports. The SDK
retryer configured by core.Load stays disabled. Do not restart a stream
after a visible fragment. For structured output check truncation and
filtering before matching a generic invalid response.

## Choosing the structured response strategy

For a model supporting Bedrock native JSON Schema, construct the provider
with `bedrock.NewWithJSONSchema(awsClient)`. Existing `New` continues to
force a result tool. Only the two structured operations change. Neither
constructor probes a destination or retries a rejected request in another
format. Select a reviewed strategy at assembly and pass the same
`llm.StructuredProvider` to the application. Use
`llm.ConverseJSONWithUsage` for local schema and business validation.
