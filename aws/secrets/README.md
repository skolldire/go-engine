# aws/secrets

Construct a client with a shared AWS session. Use the Go port in business code.
Set TTL through Config and pass middleware through Dependencies when needed.

```go
settings := secrets.DefaultConfig()
client, err := secrets.New(session, settings, secrets.Dependencies{})
// Check err before using the client.
```

Example operation: `GetJSON[Settings](ctx, client, "app/settings")`. The package `secretstest` provides an in-memory implementation.
