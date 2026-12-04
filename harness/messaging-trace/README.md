# Kafka and RabbitMQ trace propagation

The integration tests publish and consume one message through separate
broker clients. They verify the exact `traceparent` header and the recorded
OpenTelemetry consumer span's trace ID and remote parent span ID.

Run the tests with Kafka topic administration and RabbitMQ queue declaration
permission. The harness creates and removes its own topics and queues.

```sh
GO_ENGINE_TEST_KAFKA_ADDR=127.0.0.1:9092 \
GO_ENGINE_TEST_RABBITMQ_URL=amqp://guest:guest@127.0.0.1:5672/ \
go test -race -count=3 -v ./harness/messaging-trace/...
```
