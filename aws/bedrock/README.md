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
