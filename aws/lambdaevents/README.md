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
because other records from that invocation can be delivered again. HTTP
supports API Gateway HTTP API payload format 2.0.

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
DynamoDB Streams. It recognizes EventBridge version 0 metadata and HTTP v2
request context. Mixed batches, conflicting envelopes, unknown formats and
unconfigured routes return an error. Responses from the typed adapters,
including partial batch failures, pass through unchanged.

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
