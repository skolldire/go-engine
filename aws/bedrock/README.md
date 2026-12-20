# AWS Bedrock

Invoke a model or inference profile with Converse and decode a typed result.

```go
client, err := bedrock.New(session, bedrock.Config{ModelID: modelID})
result, err := bedrock.ConverseJSON(ctx, client, bedrock.Request[Classification]{
    System: instructions, Prompt: message, Schema: schema, Validate: validate,
})
```

Check each error before continuing. Select a model that supports Converse,
system instructions and the `any` tool choice. The application identity needs
`bedrock:InvokeModel` for the model or inference profile. Set the AWS region
and operation timeout via the shared session.

Converse requests a single tool call carrying the result. The caller provides
its JSON object schema and a validator for the decoded Go value. The client
requires the expected tool and rejects malformed results, unexpected fields
when decoding structs and values rejected by the validator. The tool serves
as a response format and has no side effects in the client.

The [builder example](../../examples/assembled-app) classifies a support ticket
into a category and priority. AWS Emulator generates synthetic tool arguments
from the schema, so the integration test exercises the HTTP and typed response
contract. Model quality requires evaluation with a deployed model.

## Text embeddings

```go
client, err := bedrock.New(session, bedrock.Config{
    ModelID: bedrock.TitanTextEmbeddingsV2, EmbeddingDimensions: 256,
})
// Check err before using the client.
vector, err := client.Embed(ctx, "I was charged twice")
```

`Embed` calls `InvokeModel` once and returns a normalized `[]float32`.
Choose 256, 512, or 1024 dimensions, with 1024 by default. Use the same
model and dimension for indexing and searching. The Bedrock service also
enforces the model's token limit.

AWS Emulator currently accepts `InvokeModel` but returns a model error for
Titan embeddings. Tests use a deterministic HTTP fixture for the inference
response and AWS Emulator for S3 Vectors.

## Test doubles

Use `bedrocktest.Embeddings` as a deterministic text-to-vector map or inject
a `bedrocktest.Reply` in place of a typed Converse function. Both run without
credentials or a model endpoint.

## Stream retry boundary

StreamText allows caller-supplied session middleware to repeat an attempt
before the first callback. Once a fragment reaches the callback, further
serial attempts within that operation return the original outcome without
opening another stream. This includes a callback that returns an error.
A fresh call starts a new operation. Track visible output in any outer retry
or fallback policy. The session's SDK retryer is unchanged.

## Native JSON Schema output

`ConverseJSONWithSchema(ctx, client, request, options)` uses the same typed
request, validator and result metadata as ConverseJSONWithMetadata. Select
it explicitly for a model supporting the [Converse structured output format](https://docs.aws.amazon.com/bedrock/latest/userguide/structured-output.html).
It sends outputConfig.textFormat without a tool, accepts a single text
block ending in end_turn and applies strict decoding and the supplied
validator. It never falls back to another strategy. For independent local
JSON Schema enforcement use llm.ConverseJSONWithUsage with the matching
llm/bedrock constructor.

## Native asynchronous invocations

Use [StartAsyncInvoke](https://docs.aws.amazon.com/bedrock/latest/APIReference/API_runtime_StartAsyncInvoke.html)
for a model with an asynchronous input format. This API is separate from
Converse and from batch inference jobs. The application supplies the native
JSON object, a durable request token and an authorized S3 output prefix.

```go
arn, err := client.StartAsync(ctx, bedrock.AsyncRequest{
    Token: intentID, Input: modelInput, OutputURI: outputPrefix,
})
if err != nil { return err }
if err := saveInvocation(ctx, arn); err != nil { return err }
wait, cancel := context.WithTimeout(ctx, time.Minute)
defer cancel()
job, err := client.WaitAsync(wait, arn, 2*time.Second)
if err != nil { return err }
return processOutput(ctx, job.OutputURI)
```

Persist the token and input identity before submitting. After an ambiguous
submission use the same token and identical request. GetAsync retrieves one
[status snapshot](https://docs.aws.amazon.com/bedrock/latest/APIReference/API_runtime_GetAsyncInvoke.html).
WaitAsync requires a deadline and positive interval. Cancellation only
stops local polling. Resume with the persisted ARN. Failed returns a status
from GetAsync and ErrInvocationFailed from WaitAsync. Unknown statuses and
invalid references fail closed. Raw exposes additional SDK options.

Scope bedrock:InvokeModel and bedrock:GetAsyncInvoke to the intended resources.
Provision output bucket write access, KMS access when configured and separate
read access for the consumer. Verify the exact IAM and model configuration
in the target account. Tests use local SDK protocol fixtures.
