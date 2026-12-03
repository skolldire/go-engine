# aws/function

```go
port, err := function.New(session, function.DefaultConfig(), function.Dependencies{})
if err != nil { return err }
answer, err := function.Invoke[Request, Response](ctx, port, "calculate", request)
```

Request and response values use JSON. A synchronous remote application failure matches ErrFunction.

Use `functiontest` to exercise the port without AWS.

Run `make aws-emulator-test` from the repository root for the AWS Emulator
integration. The test creates an execution role and a Python function, waits
until Lambda reports the function active, invokes it through the typed Go
adapter, checks the computed result, and deletes the function and role.
