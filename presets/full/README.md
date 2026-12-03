# presets/full

Open assembles an HTTP application with a named SQL pool, Redis, SQS and
OpenTelemetry. Pass a SQL provider, build business routes with the typed
resources, and use the caller-owned engine.Stack for unwind and shutdown.
See [the assembled orders example](../../examples/assembled-app).

Set `Dependencies.OpenRedis` to use an alternative Redis provider, such as
the ElastiCache IAM provider. The preset owns the returned client through
the caller's stack.
