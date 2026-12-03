# aws/core

Load one session and supply it to each AWS adapter.

```go
session, err := core.Load(ctx, core.Config{Region: "us-east-1"})
```

Omit `Region` to use the standard AWS region chain. Credentials use the
standard AWS credential chain. The default request timeout is 30 seconds.

`Session.WithMiddleware` returns a session with a default decorator. Calls
with `wrap == nil` use that decorator, including writes and non-retryable
calls. An adapter-supplied decorator takes precedence. Use
`session.WithMiddleware(nil)` for a session without a default. `CallRead`
marks operations that a retry decorator can repeat after throttling or timeout.

Use `errors.Is` with exported sentinels and `errors.As` to inspect AWS errors.
`Raw` exposes the SDK configuration.

For local development, start [AWS Emulator](https://github.com/aws/aws-emulator)
and set `Endpoint` to `https://127.0.0.1:9297`. Set `AWS_CA_BUNDLE` and
`AWS_SHARED_CREDENTIALS_FILE` to the instance's `ca.pem` and
`emulator_credentials` files. From the repository root, `make aws-emulator-test`
starts a disposable instance in Docker and runs the adapter integration tests.
