# AWS SageMaker

Invoke a deployed real-time endpoint by name and decode its JSON prediction.

```go
model, err := sagemaker.New(session, sagemaker.Config{EndpointName: "support-escalation"})
prediction, err := sagemaker.InvokeJSON[Features, Prediction](ctx, model, features)
```

Check each error before continuing. The endpoint must accept and return
`application/json`. Define Go types matching the deployed model's schema.
The adapter checks the response media type and rejects malformed JSON,
trailing values and unknown struct fields. The application defines any
required fields and validates the prediction's meaning.

Grant the application `sagemaker:InvokeEndpoint` for the configured endpoint.
Endpoint deployment, model artifacts and execution roles are managed separately.
The [builder example](../../examples/assembled-app) tests deployment and two
predictions from a synthetic model in AWS Emulator.

For unit tests, use [`sagemakertest.Predictor`](sagemakertest/fake.go) and supply callbacks for the operations under test.

`InvokeJSONWithOptions` accepts smaller request and response size limits
while preserving typed JSON decoding. Zero limits use the existing defaults.
