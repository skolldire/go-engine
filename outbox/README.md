# outbox

The outbox stores an event inside a transaction owned by the application.
A separate dispatcher publishes committed events through an injected broker
function. Use the PostgreSQL, MySQL or SQLite adapter and apply its schema.

## Write within the transaction

Bind the writer to the same transaction as the business change. The caller
chooses the event ID, topic, body and transaction boundary.

```go
err := pool.Tx(ctx, nil, func(ctx context.Context, tx *sql.Tx) error {
    if err := saveOrder(ctx, tx, order); err != nil {
        return err
    }
    writer, err := outboxpostgres.NewWriter(tx, writerConfig)
    if err != nil {
        return err
    }
    return outbox.AppendJSON(ctx, writer, outbox.Event{
        ID: eventID, Topic: "order.created",
    }, order)
})
```

`AppendJSON` sets the event body and content type. Use `Writer.Append` for
other encodings. Use a stable event ID when retrying the business operation.

## Dispatch with your broker

Wire a long-lived worker to the matching database store. Choose the lease
budget, publish deadlines and retry/parking policy for the application.
The dispatcher acknowledges successful publishes and keeps failed events
for retry or parking under that policy.

```go
publisher := outbox.PublisherFunc(func(ctx context.Context, event outbox.Event) error {
    _, err := events.Publish(ctx, event.Topic, json.RawMessage(event.Body))
    return err
})
err := outbox.Dispatch(ctx, dispatchConfig, outbox.Dependencies{
    Store: store, Publisher: publisher, NextAttempt: retryPolicy,
})
```

In this example `events` is an EventBridge publisher bound to the application's
bus. Select a payload that includes a stable business event ID if the
consumer uses it for deduplication. Publish can succeed before the worker
acknowledges in SQL, so consumers must tolerate re-delivery.

## Trace propagation

Inject the producer's trace context into `Event.Headers` before appending the
event. Use a carrier such as `telemetry/otel.MessagePropagation` for the hooks
in the example. SQL stores persist the carrier with the body. When the relay publishes
to SQS, pass the stored headers as the message attributes. This preserves
`traceparent` even if the relay runs later in another process.

```go
// In the transaction that appends the event.
event.Headers = propagation.Inject(requestCtx, make(map[string]string))

// In the relay's publisher. queue is an SQS client bound to a named queue.
publisher := outbox.PublisherFunc(func(ctx context.Context, event outbox.Event) error {
    ctx = propagation.Extract(ctx, event.Headers)
    _, err := queue.Send(ctx, event.Body, event.Headers)
    return err
})
```

If the queue also has an injection hook, extracting from the stored carrier
first makes that hook use the original message context. The same extraction
works with the EventBridge publisher above when its injection hook is configured.

## Behavior notes

The worker computes each claim's lease end from local monotonic time, which gives a conservative request budget. The store independently fences every write against database time, so clock skew between the worker and the database cannot extend a lease.
