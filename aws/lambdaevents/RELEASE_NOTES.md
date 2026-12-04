# v0.1.0

- Typed Lambda handlers for SQS, Kinesis, DynamoDB Streams, SNS, EventBridge
  and S3, and an HTTP API v2 adapter for Go HTTP handlers.
- Partial batch responses, deadline-aware processing, per-record panic
  isolation and optional telemetry, deduplication and dead-letter sinks.

- Optional routing for functions with multiple event sources. The router
  dispatches on AWS envelope metadata and preserves typed handler responses.
- Mixed-source functions can opt in to a direct route for JSON payloads
  without AWS envelope markers.
- `HTTPV1` and `WebSocket` handle API Gateway REST proxy and WebSocket
  invocations. Both are available through `Router`.
- Invocation spans identify the FaaS trigger, invocation and function, and
  mark the first invocation as a cold start. `HTTPWithConfig` enables this
  instrumentation for HTTP API payload format 2.0.
- `lambdatest.HTTP` accepts JSON events over a local POST endpoint.
