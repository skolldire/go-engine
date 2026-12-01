# aws/function

```go
port, err := function.New(session, function.DefaultConfig(), function.Dependencies{})
if err != nil { return err }
answer, err := function.Invoke[Request, Response](ctx, port, "calculate", request)
```

Request and response values use JSON. A synchronous remote application failure matches ErrFunction.

Use `functiontest` to exercise the port without AWS.
