# aws/core

Load one session and supply it to each AWS adapter.

```go
session, err := core.Load(ctx, core.Config{Region: "us-east-1"})
```

Omit Region to use the standard AWS region and credential chain, and set
Endpoint to reach LocalStack. The default timeout is 30 seconds. Decorators
can apply retry policies to safe operations. Raw gives advanced callers access
to SDK configuration.

Operation errors support errors.Is with the exported sentinels. Unwrap
retains the original cause for diagnostics.
