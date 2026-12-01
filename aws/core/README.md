# aws/core

Load one session and supply it to each AWS adapter.

```go
session, err := core.Load(ctx, core.Config{Region: "us-east-1"})
```

Omit Region to use the standard AWS region and credential chain, and set
Endpoint to reach AWS Emulator. The default timeout is 30 seconds. Decorators
can apply retry policies to safe operations. Raw gives advanced callers access
to SDK configuration.

Operation errors support errors.Is with the exported sentinels. Unwrap
retains the original cause for diagnostics.

For local development, start [AWS Emulator](https://github.com/aws/aws-emulator)
and set `Endpoint` to `https://127.0.0.1:9297`. Set `AWS_CA_BUNDLE` and
`AWS_SHARED_CREDENTIALS_FILE` to the instance's `ca.pem` and
`emulator_credentials` files. From the repository root, `make aws-emulator-test`
starts a disposable instance in Docker and runs the adapter integration tests.
