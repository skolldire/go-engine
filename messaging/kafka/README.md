# Kafka

`github.com/skolldire/go-engine/messaging/kafka` publishes to Kafka and processes
consumer-group records with synchronous offset commits.

```go
cfg := kafka.DefaultConfig()
cfg.Brokers, cfg.Topic = []string{"localhost:9092"}, "orders"
client, err := kafka.New(cfg, kafka.Dependencies{})
if err != nil { return err }
defer client.Close()
return client.Publish(ctx, kafka.Message{Key: []byte("42"), Value: []byte("order")})
```

Create the topic before publishing. The producer waits for `RequireAll` and
uses a hash partitioner. A publish can be partly or entirely accepted when
the caller receives an error. Set stable event IDs and make the consumer
idempotent before applying publisher retries.

Set `GroupID` to enable `Subscribe`. Each partition is processed sequentially
while different partitions can run concurrently. The handler must be safe for
concurrent calls and honor its context. A failed handler triggers a confirmed
publish to `DLQTopic`, when configured. DLQ records carry `x-original-topic`,
`x-original-partition` and `x-original-offset` for deduplication. If the
DLQ is absent, the publish fails, or the commit fails, the subscription returns.
Supervise `Subscribe` and decide when to resume. A fresh subscription starts
from the last broker-confirmed offsets. Records and DLQ writes can be redelivered.

Configure a handler retry policy in the application and give up by returning
its final error. Use `client.Ping` as a health check function. `Dependencies`
accepts optional TLS and SASL settings, and `Timeout` bounds network operations.
Cancel subscription contexts and wait for them before closing the publisher.

Run the broker tests with `GO_ENGINE_TEST_KAFKA_ADDR=localhost:9092 go test -race ./...`.
The test provisions and deletes temporary topics using the configured test broker.

## Trace propagation

Set `Dependencies.InjectHeaders` and `ExtractHeaders` to propagate context through record headers.
