# RabbitMQ provider

```yaml
rabbitmq:
  instances:
    orders:
      url: amqp://localhost
```

Load the document with the configuration source of your choice. Call
`provider.New(snapshot, "orders", rabbitmq.Dependencies{})` and inject the
returned client. The caller registers `func(context.Context) error { return
client.Close() }` in its shutdown stack. Where boot should require broker
availability, call `Ping` with the startup context.
