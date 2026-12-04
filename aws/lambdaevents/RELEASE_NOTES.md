# Release notes

- Typed Lambda handlers for SQS, Kinesis, DynamoDB Streams, SNS, EventBridge
  and S3, and an HTTP API v2 adapter for Go HTTP handlers.
- Partial batch responses, deadline-aware processing, per-record panic
  isolation and optional telemetry, deduplication and dead-letter sinks.

Publishing this module requires versions of `aws/queue`, `aws/kinesis` and
`aws/dynamodbstreams` that contain the shared wire decoders. The development
module and standalone consumers use local replacements until those versions
are published.
- Optional routing for functions with multiple event sources. The router
  dispatches on AWS envelope metadata and preserves typed handler responses.
- Mixed-source functions can opt in to a direct route for JSON payloads
  without AWS envelope markers.
