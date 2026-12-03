# RabbitMQ

`github.com/skolldire/go-engine/messaging/rabbitmq` publishes persistent
messages with confirms and consumes with explicit AMQP acknowledgements.

```go
cfg := rabbitmq.DefaultConfig()
cfg.URL = os.Getenv("AMQP_URL")
client, err := rabbitmq.New(cfg, rabbitmq.Dependencies{})
if err != nil { return err }
defer client.Close()
return client.Publish(ctx, rabbitmq.Message{RoutingKey: "orders", Body: payload})
```

Provision the queue and bindings first. An empty exchange uses RabbitMQ's
default exchange. A returned mandatory message matches `ErrUnroutable` and
`ErrPublishFailed`. A timeout can leave the publish outcome ambiguous.

A successful `Consume` handler acknowledges one delivery. Choose `Requeue`
or `DeadLetter` for errors and panics. Configure the source queue's dead-letter
exchange and routing key before using `DeadLetter`. AMQP discards a rejected
record when the queue has no configured dead-letter route. `Consume` returns
the handler error after applying its disposition so a supervisor can restart
with backoff. Set `Prefetch` to bound in-flight deliveries per consumer.
Cancel and join consumers before closing the publisher connection. On
cancellation before settlement the broker can redeliver an outstanding record.

`WithChannel` borrows a native channel for synchronous topology operations.
`Ping` performs a broker round trip. Put logging, instrumentation and retry
policy in the application composition. `Dependencies.TLS` customizes an
`amqps` connection.

Run the real broker test with `GO_ENGINE_TEST_RABBITMQ_URL=... go test -race ./...`.
The test creates temporary queues and exercises mandatory routing and DLQ.

## Trace propagation

Set `Dependencies.InjectHeaders` and `ExtractHeaders` to propagate context through AMQP headers.

## Behavior notes

A synchronous AMQP request can still receive its response after the caller cancels. When the context is cancelled mid-request, the connection is closed and the next operation dials a new one instead of reusing that protocol stream.
