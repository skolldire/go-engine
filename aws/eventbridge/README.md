# AWS EventBridge

Construct a bus-scoped publisher once. Publish a struct in one call.

```go
cfg := eventbridge.DefaultConfig()
cfg.Bus, cfg.Source = "orders", "orders.api"
publisher, err := eventbridge.New(session, cfg, eventbridge.Dependencies{})
// Handle err.
id, err := publisher.Publish(ctx, "order.created", order)
```

Use a provisioned bus and rules. A successful call returns the event ID.
Check delivery at the rule target. EventBridge can return a successful
response for a nonexistent bus and drop the event. The publisher checks
individual entry results and surfaces explicit rejections via
`errors.Is(err, eventbridge.ErrRejected)`. Configure the bus name during
deployment. [AWS PutEvents behavior](https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-putevents.html)

With the rule's default target input, receive
`eventbridge.Envelope[OrderCreated]` using `queue.ConsumeJSON`. The original
struct is in `message.Body.Detail`. The EventBridge module depends on AWS core.
Its SQS SDK dependency is used by the integration test to provision and consume
from a disposable target.

`eventbridgetest.New()` supplies an in-memory publisher for application tests.
Run `make aws-emulator-test` for EventBridge → SQS delivery.

To propagate trace context, configure `Dependencies.InjectHeaders` and pass the
matching extractor to `DecodeDetail[T]` after decoding the rule's default
payload as `Envelope[json.RawMessage]`. The carrier travels in the reserved
`detail._go_engine_headers` field. Input transformers must preserve that field.
