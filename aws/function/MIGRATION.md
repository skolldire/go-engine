# Migration

| Legacy identifier | Replacement or guidance |
|---|---|
| `aws/pkg/integration/aws.LambdaInvoke` | Use infrastructure tools for setup and administration. Retain access to specialized operations through Raw. |
| `cap:aws.lambda-invoke` | Use `function.Invoke` through the Go port. |
