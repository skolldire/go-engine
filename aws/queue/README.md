# aws/queue

```go
session, err := core.Load(ctx, core.DefaultConfig())
if err != nil { return err }
q, err := queue.New(session, queue.Config{Name: "pedidos"}, queue.Dependencies{})
if err != nil { return err }
_, err = queue.SendJSON(ctx, q, order, nil)
```

Provision queues and redrive policy in infrastructure. The client resolves
and caches the queue URL. Consumers poll with a bounded worker count and
extend visibility while handlers run. A nil handler error acknowledges the
delivery. Other errors allow redelivery and eventually reach the configured
dead-letter queue. Handlers should honor cancellation and be idempotent.

Use `queuetest.New` when running business logic without AWS. The fake runs
handlers serially and returns a failed handler error with the message retained
for the next invocation. It does not emulate timing or a DLQ.

Set GO_ENGINE_AWS_EMULATOR_ENDPOINT and test credentials in the environment to
run the AWS Emulator integration.

## Trace propagation

Set `Dependencies.InjectHeaders` and `ExtractHeaders` to propagate context through message attributes. Both sends and batch sends use the same injector.

## Behavior notes

A handler that finishes while the consumer is shutting down still gets its message acknowledged. The delete runs without the cancelled context, bounded by the client timeout and at most five seconds.

### Deliveries and failures

Set `Workers` and `BatchSize` to control capacity. FIFO groups run in order
within a receive batch. A failure blocks subsequent deliveries from that group
in the batch. Size the shared admission budget for the requested batch capacity.

Use `RetryBase` and `RetryMax` for bounded exponential retry delays with jitter.
Return `queue.Permanent(err)` for failures that redelivery cannot resolve.
An optional `DeadLetter` callback receives the original message and attributes.
Its nil return makes the source delivery eligible for acknowledgement. Supply
a bounded sink and a stable correlation ID. A crash or lost acknowledgement
after a successful dead-letter publish can produce duplicate dead letters.
Without the callback the queue's native redrive policy handles the delivery.

Set `Envelope` to `SNS`, `EventBridge` or `S3` to decode that wire format.
SNS raw delivery uses the default `Direct` mode. S3 expects a target type that
represents the complete notification, including its Records array. An invalid
envelope is a permanent error.

Decoded SNS and EventBridge messages preserve the SQS message ID. Envelope
metadata is available through the reserved attributes `go-engine.sns.topic-arn`,
`go-engine.sns.message-id`, `go-engine.eventbridge.id`,
`go-engine.eventbridge.source` and `go-engine.eventbridge.detail-type`.

### Higher throughput

Set the worker budget to match the capacity of your downstream dependencies.
For example, 20 workers and a batch size of 10 allow two concurrent polls
with up to 10 deliveries each. With shared admission, reserve enough capacity
for the desired number of polls.

```go
opts := queue.DefaultConsumeOptions()
opts.Workers = 20
opts.BatchSize = 10
err := queue.ConsumeJSON(ctx, orders, processOrder, opts)
```

`MessageTimeout` optionally bounds handler and FIFO waiting time per received
delivery. Expired deliveries are left for redelivery. `TransportAttempts`
limits retries of transient poll and visibility request failures and ACK
attempts. Zero uses the existing policy. Individual visibility failures
continue to cancel only their affected deliveries.
