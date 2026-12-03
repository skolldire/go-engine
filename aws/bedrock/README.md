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
