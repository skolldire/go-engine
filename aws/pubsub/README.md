# aws/pubsub

Construct a client with a shared AWS session. Use the Go port in business code.
Set MaxMessageBytes through Config and pass middleware through Dependencies when needed.

```go
settings := pubsub.DefaultConfig()
client, err := pubsub.New(session, settings, pubsub.Dependencies{})
// Check err before using the client.
```

Example operation: `client.Publish(ctx, "orders", order, nil)`. The package `pubsubtest` provides an in-memory implementation.

## Trace propagation

Set `Dependencies.InjectHeaders` to propagate context through SNS message attributes. A downstream consumer extracts it from the delivered attributes.
