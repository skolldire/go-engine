# aws/storage

Construct a client with a shared AWS session. Use the Go port in business code.
Set Bucket through Config and pass middleware through Dependencies when needed.

```go
settings := storage.DefaultConfig()
client, err := storage.New(session, settings, storage.Dependencies{})
// Check err before using the client.
```

Example operation: `PutJSON(ctx, client, "order", order)`. The package `storagetest` provides an in-memory implementation.
