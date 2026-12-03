# go-engine

Independent Go modules for HTTP services, asynchronous workflows, storage and
AWS. Import the modules your application needs and compose them with explicit
configuration and dependencies.

## Quickstart

Use Go 1.27.0 or later and an S3 bucket you can read. The example loads YAML
with Viper, logs through slog, exposes a health check, and reads S3 through
`aws/storage`. It uses the standard AWS credential chain.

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

## Choose modules by need

Import paths below are relative to `github.com/skolldire/go-engine/`.

| I need | Import |
|---|---|
| HTTP routing and middleware | `router`, `router/chi`, or `presets/httpapi` |
| Config, structured logs and probes | `config`, `config/viper`, `logging`, `health` |
| Reliable messaging | `messaging/kafka` or `messaging/rabbitmq`, with `outbox` and `inbox` plus the SQL adapters your app uses |
| AWS | `aws/core` and the needed service, such as `aws/storage`, `aws/queue`, or `aws/table` |
| Tracing and metrics | `telemetry/otel`, `router/otel`, `client/otel` |
| Cache-aside or shared quotas | `cache` or `ratelimit/redis` |
| Application assembly | `engine`, `engine/providers/*`, and `presets/full` |

The [module catalog](modules.tsv) lists all import paths and release tracks.

## Versions

The current catalog lists library modules as **unreleased**. Use this checkout
for evaluation. Published pre-v1 modules can change API across minor versions;
pin the module versions your application uses. The
[release guide](RELEASING.md) explains the release tracks, and
[Compatibility](COMPATIBILITY.md) covers Go versions and API stability.
