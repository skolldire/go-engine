# Kafka provider

```yaml
kafka:
  instances:
    orders:
      brokers: ["localhost:9092"]
      topic: orders
      group_id: order-service
```

Load the document with the configuration source of your choice. Call
`provider.New(snapshot, "orders", kafka.Dependencies{})` and inject the returned
client, for example into an outbox publisher. The caller registers
`func(context.Context) error { return client.Close() }` in its shutdown stack.
