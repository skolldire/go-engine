# Kafka migration

Construct a validated client from `DefaultConfig`, then inject its publisher
and subscriber methods or the caller's own interfaces. Publish is synchronous.
The configuration and timeout are explicit Go parameters. Assign L20 provider
migrations to the separate engine integration.

| Legacy identifier | Replacement |
|---|---|
| `messaging/pkg/integration/kafka.Client` | `*kafka.Client` |
| `messaging/pkg/integration/kafka.Config` | `kafka.Config` with `DefaultConfig`; see options below |
| `messaging/pkg/integration/kafka.Consumer` | `kafka.Consumer`; own the subscription context |
| `messaging/pkg/integration/kafka.ErrNoDLQ` | `kafka.ErrNoDLQ`; the subscription returns the cause |
| `messaging/pkg/integration/kafka.Handler` | `kafka.Handler`; can run concurrently across partitions |
| `messaging/pkg/integration/kafka.KafkaChecker` | `health.CheckerFunc(client.Ping)` in application wiring |
| `messaging/pkg/integration/kafka.KafkaChecker.Check` | `client.Ping(ctx)`; checks Kafka protocol |
| `messaging/pkg/integration/kafka.Message` | `kafka.Message`; key hashing controls partition selection |
| `messaging/pkg/integration/kafka.NewChecker` | Pass `client.Ping` to health composition |
| `messaging/pkg/integration/kafka.NewClient` | `kafka.New(cfg, deps)`; construction returns validation errors |
| `messaging/pkg/integration/kafka.NewConsumer` | `kafka.New` with `GroupID`; call `Subscribe` |
| `messaging/pkg/integration/kafka.NewProducer` | `kafka.New`; call `Publish` and `Close` |
| `messaging/pkg/integration/kafka.Producer` | `kafka.Producer`; concrete client owns `Close` |
| `cap:kafka.dlq-and-commit` | `Subscribe` commits synchronously after success or a confirmed DLQ write; terminal failure stops the subscription |
| `cap:kafka.health-checker` | Convert `client.Ping` to `health.CheckerFunc` |

Remove the legacy `async` and `commit_interval` settings. Set per-handler
retry policy at the call site in place of `max_retries` and `retry_backoff`.
The adapter uses the driver fetch-size defaults in place of `min_bytes` and
`max_bytes`. `timeout` bounds fetch wait in place of `max_wait`. Use the
delivery identity from the topic, partition and offset header triplet in the
DLQ. Record error details in the handler's own slog logger where appropriate.
