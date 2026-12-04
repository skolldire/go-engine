# go-engine

Independent Go modules for HTTP services, asynchronous workflows, storage and
AWS. Each module has its own `go.mod`, so an application imports only what it
uses and resolves only those dependencies. Modules are assembled with explicit
configuration and explicit dependencies: nothing reads the environment, starts
background work or registers global state on import.

- **Go 1.27.0 or later.** See [Compatibility](COMPATIBILITY.md).
- **Module versions:** see [Versions](#versions) for catalog approvals and published tags.

## Quickstart

With Docker running, start the HTTP example and a local S3 bucket:

```sh
make quickstart
```

Once the server is listening, open another terminal:

```sh
curl -i http://127.0.0.1:8080/health
curl http://127.0.0.1:8080/objects/hello.txt
```

AWS Emulator creates the bucket and sample file using local credentials.
Press Ctrl+C to stop the service and remove the containers. Set
`GO_ENGINE_QUICKSTART_PORT` to change the host port. The first run downloads
the container images and Go dependencies.

### Use your own S3 bucket

With Go 1.27.0 or later and an S3 bucket you can read, run the same service
using the standard AWS credential chain:

```sh
cd examples/assembled-app
mkdir -p /tmp/go-engine-quickstart
cat > /tmp/go-engine-quickstart/quickstart.yaml <<'YAML'
listen: "127.0.0.1:8080"
aws:
  region: us-east-1
bucket: your-existing-bucket
YAML

go build -o /tmp/go-engine-quickstart/server ./quickstart
cd /tmp/go-engine-quickstart
./server
```

In another terminal:

```sh
curl -i http://127.0.0.1:8080/health
curl -i http://127.0.0.1:8080/objects/my-file.txt
```

See the [quickstart source](examples/assembled-app/quickstart/main.go) and the
[assembled application](examples/assembled-app) for named providers, YAML,
OpenTelemetry and AWS Emulator integration.

## How every module works

Most modules follow the same contract, so learning one teaches the rest:

1. **Start from `DefaultConfig()`** and set the fields that have no safe
   default. Each module README lists its fields, defaults and rules.
2. **Construct with `New(cfg, Dependencies{...})`** (or `Open` for modules
   that need I/O to start). Construction validates the configuration first.
   `Config.Validate()` is also exported, so you can check configuration
   at startup on its own.
3. **Configuration is never completed silently.** A zero literal is rejected
   rather than filled in, so a missing setting fails at startup instead of in
   production.
4. **Errors are typed.** Invalid configuration returns a `*ConfigError` with
   the field and a fixed reason, wrapping the module's `ErrInvalidConfig`.
   Messages name the field rather than echoing the rejected value, because
   values can hold credentials. Match with `errors.Is` and `errors.As`, never
   with error text.
5. **Dependencies are injected, not discovered.** Loggers, tracers, AWS
   sessions, SQL pools and transports are passed in. A module closes only what
   it created; a borrowed resource stays the caller's to close.
6. **The application owns lifecycle.** Anything that holds resources exposes
   `Close`, and the application decides when to call it (see
   [Assembling an application](#assembling-an-application)).

```go
cfg := httpclient.DefaultConfig()
cfg.BaseURL = "https://inventory.internal/api/v1"
cfg.MaxResponseBytes = 1 << 20
cfg.Transport.MaxConnsPerHost = 16

client, err := httpclient.New(cfg, httpclient.Dependencies{})
if errors.Is(err, httpclient.ErrInvalidConfig) {
	var bad *httpclient.ConfigError
	errors.As(err, &bad) // bad.Field == "BaseURL", bad.Reason == "is required", ...
}
```

## Adding a module to your project

Until modules are published, depend on a local checkout with a `replace`
directive, exactly as the consumers under
[`examples/standalone`](examples/standalone) do:

```go
// go.mod
module example.com/orders

go 1.27.0

require github.com/skolldire/go-engine/httpclient v0.0.0

replace github.com/skolldire/go-engine/httpclient => ../go-engine/httpclient
```

A module that depends on other go-engine modules needs a `replace` for each of
them; copy the `replace` block from that module's standalone consumer. Once a
module is released, drop the `replace` and pin its version:

```sh
go get github.com/skolldire/go-engine/httpclient@vX.Y.Z
```

## Choose modules by need

Import paths below are relative to `github.com/skolldire/go-engine/`.

| I need | Start with |
|---|---|
| HTTP routing and middleware | `router`, `router/chi`, or `presets/httpapi` for a ready API and operations server |
| Authentication | `auth/jwt` and `auth/jwt/http` |
| Request validation | `validation` and `validation/playground` |
| Calling other HTTP services | `httpclient` (or `httpclient/resty`) composed with `resilience` |
| Retries, circuit breaking and rate limits | `resilience`, built on `retry`, `circuitbreaker` and `ratelimit`; `ratelimit/redis` for limits shared across replicas |
| Configuration | `config` with `config/yaml` or `config/viper`; `aws/parameterstore` and `aws/appconfig` for remote values |
| Structured logs and health probes | `logging`, `health`, `router/operations` |
| Tracing and metrics | `telemetry/otel` with `telemetry/otlpgrpc` or `telemetry/otlphttp`, then `router/otel` and `client/otel` |
| SQL | `database/atomic` with `database/postgres`, `database/mysql` or `database/sqlite`; `database/gorm/*` for GORM |
| Exactly-once effects over at-least-once delivery | `idempotency`, `inbox` and `outbox` with the SQL adapter you use |
| Messaging | `messaging/kafka` or `messaging/rabbitmq`; `aws/queue`, `aws/pubsub`, `aws/eventbridge` or `aws/kinesis` on AWS |
| Cache-aside | `cache` with `database/redis/native` or `database/memcached/native` |
| gRPC | `rpc/grpc` |
| AWS services | `aws/core` for the shared session, then the service module, such as `aws/storage`, `aws/table` or `aws/secrets` |
| Assembling everything from YAML | `engine`, `engine/providers/*`, and `presets/aws` or `presets/full` |

For typed AI responses, use the [LLM port](llm/README.md) and select the
[OpenAI-compatible provider](llm/openai/README.md) or [Bedrock provider](llm/bedrock/README.md) at assembly.

## Composing modules

Base modules know nothing about each other. Cross-cutting behavior is added by
wrapping a typed operation from the outside, so one layer owns each concern and
two layers never multiply each other's retries:

- `client` defines the typed operation (`client.Operation[T]`).
- `resilience.Wrap` adds a total budget, retries, rate and concurrency
  admission, a circuit breaker and a per-attempt timeout, in that fixed order.
- `client/logging` and `client/otel` wrap the resilient operation, so one
  logical call produces one log record and one span, however many attempts it
  took.

The [`httpclient` composition section](httpclient/README.md#composition) shows
the full shape, including a retry classifier that never replays a non-idempotent
request.

## Assembling an application

[`engine`](engine/README.md) loads an immutable configuration snapshot from
explicit sources. Provider functions in `engine/providers/*` decode a named
instance from that snapshot and return a typed client; the application keeps
those clients in its own variables and registers each closer on an
application-owned `engine.Stack`, which closes them in reverse order:

```go
snap, err := engine.Load(ctx, engine.DefaultConfig(), deps)
if err != nil {
	return err
}
var resources engine.Stack
defer func() {
	shutdown, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	err = errors.Join(err, resources.Close(shutdown))
}()
```

Adapters never import the builder or the presets, so any of them can also be
used on its own. The [assembled application](examples/assembled-app) is the
complete YAML-to-HTTP reference: named providers, SQL, Redis, SQS, outbox,
OpenTelemetry and AWS Emulator integration.

## Testing your integration

- **In-memory doubles.** Many AWS modules ship a `*test` package with an
  in-memory implementation of the module's port: `aws/queue/queuetest`,
  `aws/storage/storagetest`, `aws/table/tabletest`, `aws/mail/mailtest`,
  `aws/secrets/secretstest`, and others under `aws/`. `cache/cachetest` does
  the same for cache stores. Business code that depends on the port runs
  unchanged against them.
- **Redis in tests.** [`testkit/database/redis`](testkit/database/redis/README.md)
  runs an in-process Redis (Miniredis) that your normal client connects to,
  with `FastForward` to advance expiration.
- **AWS without an account.** `make example-e2e` and `make aws-emulator-test`
  run the assembled application and the AWS suite against AWS Emulator in
  Docker.

## Module index

See the [module architecture guide](docs/modularization.md) for shared contracts and architecture decisions.

Every module has a README with its API, configuration table, errors and
behavior. [`modules.tsv`](modules.tsv) is the catalog of import paths, kinds and
release tracks; `./scripts/modules.sh table` prints it.

**Configuration:** [`config`](config/README.md), [`config/viper`](config/viper/README.md), [`config/yaml`](config/yaml/README.md), [`aws/parameterstore`](aws/parameterstore/README.md), [`tools/confmigrate`](tools/confmigrate/README.md)

**HTTP:** [`health`](health/README.md), [`router/errors`](router/errors/README.md), [`router`](router/README.md), [`router/chi`](router/chi/README.md), [`router/operations`](router/operations/README.md), [`auth/jwt`](auth/jwt/README.md), [`auth/jwt/http`](auth/jwt/http/README.md), [`httpclient`](httpclient/README.md), [`httpclient/resty`](httpclient/resty/README.md), [`validation`](validation/README.md), [`validation/playground`](validation/playground/README.md), [`presets/httpapi`](presets/httpapi/README.md), [`router/otel`](router/otel/README.md)

**Outbound I/O and resilience:** [`concurrency`](concurrency/README.md), [`cache`](cache/README.md), [`client`](client/README.md), [`retry`](retry/README.md), [`circuitbreaker`](circuitbreaker/README.md), [`ratelimit`](ratelimit/README.md), [`ratelimit/redis`](ratelimit/redis/README.md), [`resilience`](resilience/README.md), [`client/logging`](client/logging/README.md), [`client/otel`](client/otel/README.md)

**Observability:** [`logging`](logging/README.md), [`telemetry/otel`](telemetry/otel/README.md), [`telemetry/otlpgrpc`](telemetry/otlpgrpc/README.md), [`telemetry/otlphttp`](telemetry/otlphttp/README.md)

**SQL and durable workflows:** [`database/atomic`](database/atomic/README.md), [`database/postgres`](database/postgres/README.md), [`database/mysql`](database/mysql/README.md), [`database/sqlite`](database/sqlite/README.md), [`database/gorm`](database/gorm/README.md), [`database/gorm/postgres`](database/gorm/postgres/README.md), [`database/gorm/mysql`](database/gorm/mysql/README.md), [`database/gorm/sqlite`](database/gorm/sqlite/README.md), [`idempotency`](idempotency/README.md), [`idempotency/postgres`](idempotency/postgres/README.md), [`idempotency/mysql`](idempotency/mysql/README.md), [`idempotency/sqlite`](idempotency/sqlite/README.md), [`inbox`](inbox/README.md), [`inbox/postgres`](inbox/postgres/README.md), [`inbox/mysql`](inbox/mysql/README.md), [`inbox/sqlite`](inbox/sqlite/README.md), [`outbox`](outbox/README.md), [`outbox/postgres`](outbox/postgres/README.md), [`outbox/mysql`](outbox/mysql/README.md), [`outbox/sqlite`](outbox/sqlite/README.md)

**Redis, Memcached and MongoDB:** [`database/redis/native`](database/redis/native/README.md), [`database/memcached/native`](database/memcached/native/README.md), [`database/mongodb/native`](database/mongodb/native/README.md), [`testkit/database/redis`](testkit/database/redis/README.md)

**Messaging and RPC:** [`messaging/kafka`](messaging/kafka/README.md), [`messaging/rabbitmq`](messaging/rabbitmq/README.md), [`rpc/grpc`](rpc/grpc/README.md)

**AWS:** [`aws/core`](aws/core/README.md), [`aws/queue`](aws/queue/README.md), [`aws/storage`](aws/storage/README.md), [`aws/secrets`](aws/secrets/README.md), [`aws/secretsmanager`](aws/secretsmanager/README.md), [`aws/pubsub`](aws/pubsub/README.md), [`aws/eventbridge`](aws/eventbridge/README.md), [`aws/scheduler`](aws/scheduler/README.md), [`aws/stepfunctions`](aws/stepfunctions/README.md), [`aws/appconfig`](aws/appconfig/README.md), [`aws/kinesis`](aws/kinesis/README.md), [`aws/kms`](aws/kms/README.md), [`aws/textract`](aws/textract/README.md), [`aws/rekognition`](aws/rekognition/README.md), [`aws/comprehend`](aws/comprehend/README.md), [`aws/dynamodbstreams`](aws/dynamodbstreams/README.md), [`aws/rds`](aws/rds/README.md), [`aws/elasticache`](aws/elasticache/README.md), [`aws/sts`](aws/sts/README.md), [`aws/opensearch`](aws/opensearch/README.md), [`aws/verifiedpermissions`](aws/verifiedpermissions/README.md), [`aws/s3vectors`](aws/s3vectors/README.md), [`aws/appsync/events`](aws/appsync/events/README.md), [`aws/transcribe`](aws/transcribe/README.md), [`aws/location/places`](aws/location/places/README.md), [`aws/location/routes`](aws/location/routes/README.md), [`aws/sagemaker`](aws/sagemaker/README.md), [`aws/firehose`](aws/firehose/README.md), [`aws/bedrock`](aws/bedrock/README.md), [`aws/function`](aws/function/README.md), [`aws/table`](aws/table/README.md), [`aws/mail`](aws/mail/README.md), [`aws/auth`](aws/auth/README.md)

**Application assembly:** [`engine/providers/aws/queue`](engine/providers/aws/queue/README.md), [`engine`](engine/README.md), [`engine/providers/kafka`](engine/providers/kafka/README.md), [`engine/providers/rabbitmq`](engine/providers/rabbitmq/README.md), [`engine/providers/aws/storage`](engine/providers/aws/storage/README.md), [`engine/providers/aws/pubsub`](engine/providers/aws/pubsub/README.md), [`engine/providers/aws/secrets`](engine/providers/aws/secrets/README.md), [`engine/providers/aws/mail`](engine/providers/aws/mail/README.md), [`engine/providers/aws/auth`](engine/providers/aws/auth/README.md), [`engine/providers/aws/table`](engine/providers/aws/table/README.md), [`engine/providers/aws/appconfig`](engine/providers/aws/appconfig/README.md), [`engine/providers/aws/kinesis`](engine/providers/aws/kinesis/README.md), [`engine/providers/aws/kms`](engine/providers/aws/kms/README.md), [`engine/providers/aws/textract`](engine/providers/aws/textract/README.md), [`engine/providers/aws/rekognition`](engine/providers/aws/rekognition/README.md), [`engine/providers/aws/comprehend`](engine/providers/aws/comprehend/README.md), [`engine/providers/aws/dynamodbstreams`](engine/providers/aws/dynamodbstreams/README.md), [`engine/providers/aws/rds`](engine/providers/aws/rds/README.md), [`engine/providers/aws/elasticache`](engine/providers/aws/elasticache/README.md), [`engine/providers/aws/sts`](engine/providers/aws/sts/README.md), [`engine/providers/aws/opensearch`](engine/providers/aws/opensearch/README.md), [`engine/providers/aws/verifiedpermissions`](engine/providers/aws/verifiedpermissions/README.md), [`engine/providers/aws/s3vectors`](engine/providers/aws/s3vectors/README.md), [`engine/providers/aws/appsync/events`](engine/providers/aws/appsync/events/README.md), [`engine/providers/aws/transcribe`](engine/providers/aws/transcribe/README.md), [`engine/providers/aws/location/places`](engine/providers/aws/location/places/README.md), [`engine/providers/aws/location/routes`](engine/providers/aws/location/routes/README.md), [`engine/providers/aws/sagemaker`](engine/providers/aws/sagemaker/README.md), [`engine/providers/aws/firehose`](engine/providers/aws/firehose/README.md), [`engine/providers/aws/bedrock`](engine/providers/aws/bedrock/README.md), [`engine/providers/aws/function`](engine/providers/aws/function/README.md), [`engine/providers/redis`](engine/providers/redis/README.md), [`engine/providers/memcached`](engine/providers/memcached/README.md), [`engine/providers/mongodb`](engine/providers/mongodb/README.md), [`engine/providers/sqlite`](engine/providers/sqlite/README.md), [`engine/providers/mysql`](engine/providers/mysql/README.md), [`engine/providers/postgres`](engine/providers/postgres/README.md), [`engine/providers/gorm`](engine/providers/gorm/README.md), [`engine/providers/grpcclient`](engine/providers/grpcclient/README.md), [`engine/providers/grpcserver`](engine/providers/grpcserver/README.md), [`engine/providers/httpclient`](engine/providers/httpclient/README.md), [`engine/providers/telemetry`](engine/providers/telemetry/README.md), [`presets/aws`](presets/aws/README.md), [`presets/full`](presets/full/README.md)

**Utilities:** [`utilities`](utilities/README.md)

**Examples and verification harnesses:** [`resilience/integration`](resilience/integration/README.md), [`client/otel/integration`](client/otel/integration/README.md), [`harness/legacy-inventory`](harness/legacy-inventory/README.md), [`harness/messaging-trace`](harness/messaging-trace/README.md), [`examples/standalone/app-http`](examples/standalone/app-http/README.md), [`harness/sql-integration`](harness/sql-integration/README.md), [`examples/standalone/durable-sql`](examples/standalone/durable-sql/README.md), [`examples/assembled-app`](examples/assembled-app/README.md)

## Developing go-engine

```sh
make test                                   # unit tests of every module
make lint                                   # golangci-lint per module
make lint-arch                              # dependency boundaries
make check-module M=httpclient MODE=quick   # one module, offline
./scripts/modules.sh download               # fill the module cache before offline checks
```

Offline checks run with `GOWORK=off`, `GOPROXY=off` and `-mod=readonly`, so run
`./scripts/modules.sh download` first. Register a new module in `modules.tsv`,
`go.work` and a standalone consumer; `./scripts/modules.sh validate` checks that
they agree.

Code carries no explanatory comments. Exported identifiers keep a short doc
comment for `go doc` and pkg.go.dev, and toolchain directives (`//go:embed`,
`//nolint`, `#nosec`) stay. Everything else a user or maintainer needs, from
contracts to design decisions, goes in the module README.

## Versions

The catalog records approved module versions. A version becomes installable
when its module tag is published. Use this checkout to evaluate pending
versions. Published pre-v1 modules can change API across minor versions, so
pin the module versions your application uses. The
[release guide](RELEASING.md) explains the release tracks,
[Compatibility](COMPATIBILITY.md) covers Go versions and API stability, and
[Migration](MIGRATION.md) covers the move from the legacy single module.
