# Contract index

This index points to module-owned references. For the complete live inventory,
including providers, presets and examples, see [modules.tsv](../../modules.tsv)
or run `./scripts/modules.sh table` from the repository root.

| If you need | Start here |
| --- | --- |
| Typed configuration and input validation | [Config](../../config/README.md), [Viper source](../../config/viper/README.md), [validation](../../validation/README.md) |
| Named instances and a complete application | [Engine](../../engine/README.md), [full preset](../../presets/full/README.md), [assembled example](../../examples/assembled-app/README.md) |
| HTTP routing, health and auth | [Router](../../router/README.md), [Chi](../../router/chi/README.md), [health](../../health/README.md), [JWT](../../auth/jwt/README.md), [HTTP API preset](../../presets/httpapi/README.md) |
| Outbound HTTP or gRPC | [HTTP client](../../httpclient/README.md), [gRPC](../../rpc/grpc/README.md) |
| Retry, limits and concurrency | [Retry](../../retry/README.md), [circuit breaker](../../circuitbreaker/README.md), [resilience](../../resilience/README.md), [concurrency](../../concurrency/README.md), [rate limiting](../../ratelimit/README.md) |
| SQL and transactions | [Atomic SQL](../../database/atomic/README.md), [PostgreSQL](../../database/postgres/README.md), [MySQL and MariaDB](../../database/mysql/README.md), [SQLite](../../database/sqlite/README.md), [GORM](../../database/gorm/README.md) |
| Cache and document stores | [Cache-aside](../../cache/README.md), [Redis](../../database/redis/native/README.md), [Memcached](../../database/memcached/native/README.md), [MongoDB](../../database/mongodb/native/README.md) |
| Broker messaging | [Kafka](../../messaging/kafka/README.md), [RabbitMQ](../../messaging/rabbitmq/README.md), [SQS](../../aws/queue/README.md) |
| Transactional messaging and request replay | [Outbox](../../outbox/README.md), [inbox](../../inbox/README.md), [idempotency](../../idempotency/README.md) |
| AWS sessions, secrets and storage | [AWS core](../../aws/core/README.md), [AWS preset](../../presets/aws/README.md), [Parameter Store](../../aws/parameterstore/README.md), [Secrets Manager](../../aws/secretsmanager/README.md), [S3](../../aws/storage/README.md) |
| Azure identity | [Azure core](../../azure/core/README.md) |
| Typed LLM responses | [LLM port](../../llm/README.md), [OpenAI-compatible](../../llm/openai/README.md), [Bedrock provider](../../llm/bedrock/README.md) |
| Logging, metrics and distributed traces | [Logging](../../logging/README.md), [OpenTelemetry](../../telemetry/otel/README.md), [router tracing](../../router/otel/README.md), [OTLP gRPC](../../telemetry/otlpgrpc/README.md), [OTLP HTTP](../../telemetry/otlphttp/README.md) |

For an exact import path, read the `module` directive in its `go.mod` or use
the catalog’s path column. Find migration guidance in the destination module’s
`MIGRATION.md`.
