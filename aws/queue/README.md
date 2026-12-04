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
