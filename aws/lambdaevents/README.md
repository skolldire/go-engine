# Lambda event adapters

Use `github.com/skolldire/go-engine/aws/lambdaevents` (package `lambdaevents`) to adapt
Lambda inputs to typed Go handlers. A SQS business handler can run through
`queue.ConsumeJSON` on a polling worker or through the Lambda runtime.

```go
handler := lambdaevents.SQS(processOrder, lambdaevents.SQSOptions{Config: lambdaevents.DefaultConfig()})
lambda.Start(handler)
```

`SQS` uses message IDs for partial failures. Standard queues process independent
records with bounded concurrency. FIFO groups preserve order and leave each
group's remaining records unprocessed after its first failure. `Kinesis` and
`DynamoDBStream` use the first failed sequence as the checkpoint for the
shard-scoped invocation. A malformed stream record without a usable sequence
fails the invocation before dispatch. DynamoDB's event format does not provide
a shard ID.

Enable `ReportBatchItemFailures` on each SQS or streams event source mapping.
An optional startup call to `Config.ValidateMapping` uses a caller-provided
inspection function. Grant `lambda:GetEventSourceMapping` if the inspector
calls that API with an explicitly configured mapping UUID.

SNS, EventBridge and S3 errors mark the invocation as failed. Configure
asynchronous retries and destinations on the function, and use idempotency
because other records from that invocation can be delivered again.

The default concurrency is one with a 250 ms deadline margin. Handlers must
cooperate with context cancellation. Inject a header extractor, tracer and
flush function to trace across invocations. For durable side effects, bind the
deduplication callback with `DeduplicateWithInbox`, passing the application's
`inbox.Store` and transaction runner. Database effects and the inbox entry
commit together when both use that transaction. External effects still need
their own idempotency.

A dead-letter sink receives the original record, including its correlation
metadata. A successful sink write marks a permanent failure handled. Sink
writes and source acknowledgement can be separated by a crash, so use a
stable deduplication key at the sink.

Use `lambdatest` for contract tests with typed event fixtures.

## Routing multiple sources

Use the optional `Router` when one Lambda function receives several AWS event
types. Register the same typed handlers you would pass directly to
`lambda.Start`.

```go
lambda.Start(lambdaevents.Router(lambdaevents.Routes{
    SQS: lambdaevents.SQS(processOrder, lambdaevents.SQSOptions{}),
    HTTP: lambdaevents.HTTP(httpHandler),
}))
```

The router uses exact record source markers for SQS, SNS, S3, Kinesis and
DynamoDB Streams. It recognizes EventBridge version 0 metadata and API
Gateway REST, HTTP v2 and WebSocket request contexts. Mixed batches, conflicting envelopes, unknown formats and
unconfigured routes return an error. Responses from the typed adapters,
including partial batch failures, pass through unchanged.

Set `Direct` to handle unwrapped JSON from Step Functions or the Lambda Invoke
API. Use `lambdaevents.Direct` to adapt a typed handler:

```go
lambda.Start(lambdaevents.Router(lambdaevents.Routes{
    SQS:    lambdaevents.SQS(processOrder, lambdaevents.SQSOptions{}),
    Direct: lambdaevents.Direct(runOrder),
}))
```

The direct route runs only for valid JSON without top-level AWS envelope
markers. The reserved keys include `records`, `requestContext`, `detail-type`,
`eventSource` and `httpMethod`, regardless of case. An application object
with one of those keys at the top level may return `ErrUnknownEvent`.
Wrap it as `{"payload": {...}}` and accept that wrapper in your Direct handler,
or pass your typed handler directly to `lambda.Start` for a direct-only function.
Malformed envelopes, mixed batches and recognized sources without a handler
still return an error.
An empty `Routes{}` registers no handlers and rejects every invocation.

The router checks every record's source before dispatching the batch. This
adds a metadata pass to large batches and catches mixed sources before any
handler runs. For a function with one known source, use its typed adapter
directly to avoid the routing pass.

## API Gateway and local invocation

- `HTTP` handles HTTP API payload 2.0 and Lambda function URLs.
  Use `HTTPWithConfig` to instrument its invocations.
- `HTTPV1` accepts a standard `http.Handler` for REST proxy events. It
  preserves repeated headers and query parameters and returns multi-value
  response headers, including separate cookies. Configure API Gateway
  binary media types if the handler returns binary responses.
- `WebSocket` receives typed connect, message and disconnect events. It
  passes the connection ID, route, headers, parameters and decoded body
  to the handler. API Gateway owns the connection. Configure a route
  response to return an integration body to the client or use the API
  Gateway Management API for asynchronous replies.
  [AWS WebSocket integration](https://docs.aws.amazon.com/apigateway/latest/developerguide/apigateway-websocket-api-integration-requests.html)

When a tracer is configured, invocation spans include `faas.trigger` and
`faas.coldstart`. Cold start is tracked per constructed handler, or per
router when using autodetection. Lambda runtime context supplies the request
ID (`faas.invocation.id`) and invoked ARN. EventBridge scheduled events use
`faas.trigger=timer`. The resource
ID uses the function ARN and resolved runtime version when available.
[OpenTelemetry AWS Lambda conventions](https://opentelemetry.io/docs/specs/semconv/faas/aws-lambda/)

For local development, mount `lambdatest.HTTP(lambdaevents.Router(routes))`
on a loopback HTTP server. POST a JSON event from `lambdatest` or an AWS event
sample. The endpoint returns the JSON Lambda result, including partial
failures, and uses an HTTP error for invocation failures.

For polling deployments, `queue.ConsumeOptions.MessageTimeout` bounds each
delivery, including FIFO wait time. `TransportAttempts` controls retry attempts
for polling, visibility renewal and acknowledgement. With Lambda event
source mappings, Lambda manages those transport operations.

## Integration coverage

The AWS Emulator suite exercises SQS polling, SNS/S3/EventBridge delivery to
SQS, and partial acknowledgement through an SQS event source mapping. The
mapping test uses a Python fixture because the emulator rejects invocation
of the `provided.al2023` runtime. Contract tests run the Go adapter with the
same partial-response schema, including FIFO and stream checkpoints.

`lambdatest` builds SQS, Kinesis, DynamoDB Streams, SNS, EventBridge and S3
fixtures. Use `FailedIDs`, `KinesisCheckpoints` and `DynamoDBCheckpoints`
to assert partial responses.

SQS records with an ID and invalid source metadata are reported individually.
If a record is missing its message ID, the invocation returns an error before
dispatching handlers. AWS requires the original message ID in a partial response.
