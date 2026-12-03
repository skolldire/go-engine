# RabbitMQ migration

Build a validated client and inject consumer-owned interfaces. The client
dials on first use. Use a bounded `Ping` where synchronous startup validation
is required. Provision topology using deployment tooling or `WithChannel`.

| Legacy identifier | Replacement |
|---|---|
| `messaging/pkg/integration/rabbitmq.Config` | `rabbitmq.Config`; use `DefaultConfig` and set `URL` |
| `messaging/pkg/integration/rabbitmq.DefaultTimeout` | `rabbitmq.DefaultConfig().Timeout` |
| `messaging/pkg/integration/rabbitmq.ErrConnection` | `rabbitmq.ErrConnection` |
| `messaging/pkg/integration/rabbitmq.ErrHandlerPanic` | `rabbitmq.ErrHandlerPanic` after the chosen failure disposition |
| `messaging/pkg/integration/rabbitmq.ErrInvalidInput` | `rabbitmq.ErrInvalidInput`; configuration errors match `ErrInvalidConfig` |
| `messaging/pkg/integration/rabbitmq.ErrPublishFailed` | `rabbitmq.ErrPublishFailed`; test `ErrUnroutable` for a mandatory return |
| `messaging/pkg/integration/rabbitmq.Message` | `rabbitmq.Message`; mandatory, persistent publishes by default |
| `messaging/pkg/integration/rabbitmq.NewClient` | `rabbitmq.New(cfg, deps)` |
| `messaging/pkg/integration/rabbitmq.RabbitMQClient` | `*rabbitmq.Client` |
| `messaging/pkg/integration/rabbitmq.RabbitMQClient.BindQueue` | `WithChannel` with `ch.QueueBind` |
| `messaging/pkg/integration/rabbitmq.RabbitMQClient.Close` | Cancel consumers and wait, then call `client.Close()` |
| `messaging/pkg/integration/rabbitmq.RabbitMQClient.Consume` | `Consume(ctx, queue, policy, handler)`; synchronous until cancellation or error |
| `messaging/pkg/integration/rabbitmq.RabbitMQClient.DeclareExchange` | `WithChannel` with `ch.ExchangeDeclare` |
| `messaging/pkg/integration/rabbitmq.RabbitMQClient.DeclareQueue` | `WithChannel` with `ch.QueueDeclare` |
| `messaging/pkg/integration/rabbitmq.RabbitMQClient.EnableLogging` | Approved discard. Add slog at the call site or use client/logging middleware |
| `messaging/pkg/integration/rabbitmq.RabbitMQClient.Publish` | `client.Publish(ctx, msg)` waits for a positive publisher confirm |
| `messaging/pkg/integration/rabbitmq.Service` | Declare a consumer-side interface for the methods used |
| `cap:rabbitmq.panic-containment` | Panics match `ErrHandlerPanic`; `Requeue` or `DeadLetter` controls disposition |

Remove legacy `with_resilience` and `enable_logging` flags and compose
those behaviors at the call site. To replace legacy `autoAck`, return nil
from the handler only after processing succeeds.
