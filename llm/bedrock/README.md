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

## Validated selection (optional)

Keep New for forced tools or NewWithJSONSchema for explicit native JSON.
Use NewValidated once at the application boundary to select from trusted
facts. The application owns required operations independently of the catalog.

```go
client, err := bedrock.NewValidated(nativeClient, bedrock.Requirements{
    bedrock.Structured: {},
    bedrock.Stream: {"system"},
}, facts, time.Now)
```

Decode facts as a JSON array of Evidence. Each entry needs model_id (exact
request ID or profile), region, operation, protocol, source, version,
observed and expires (RFC3339), supported (boolean), max_tokens (positive
except for embed) and a complete features list. Supply verified provider
metadata or reviewed local entries via the same slice. Publish a consistent
snapshot including both targets before changing model_id. Do not merge
incomplete feature sets. Conflicting current assertions or missing fresh
evidence return ErrUnknownCapability. An explicit negative or unsupported
requirement returns llm.ErrUnsupported. Validate permissions separately.
The requested profile does not identify a physical serving model.

| Operation | Protocol | Optional features and restrictions |
| --- | --- | --- |
| chat, stream | Converse, ConverseStream respectively | system, history, temperature |
| turn, stream_turn | Converse, ConverseStream respectively | Also tools and exact supported MIME types |
| structured | Converse | system, temperature and at least one of native-json or forced-tool |
| embed | InvokeModel | Titan Text Embeddings V2 only, one call per input |

Native JSON wins when both strategies are available unless forced-tool is
required. Use llm.ConverseJSONWithUsage for local schema and custom validation.
An explicit temperature of zero is sent. Chat MaxTokens zero inherits the
client limit. GenerationOptions with a pointer to zero is rejected. No top-p
translation or speculative native streaming codec is provided. Refresh by
rebuilding before expiry. No implicit probing, IAM check or live mutation.

Run the [same classifier](../../examples/assembled-app/model_reload_test.go)
with direct configuration and the engine from the repository root.

```sh
go test -race -count=1 -run '^TestInvoiceReload$' ./examples/assembled-app
(cd examples/standalone/llm/bedrock/composed && GOWORK=off go test -race -count=1 ./...)
```

The test reads app.yaml and catalog.json on explicit reload. Publish both
files as one versioned configuration in production. Retain a client through
all pending tool results. Retire owned transports after their last lease.
The example shares one session and owns no per-generation transport.
