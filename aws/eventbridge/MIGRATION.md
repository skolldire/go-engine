# Migration

EventBridge is a new adapter. For direct SDK callers, keep bus, rule and
target provisioning in deploy-time infrastructure. Replace runtime
`PutEvents` calls with `Publisher.Publish(ctx, detailType, payload)`.
`Envelope[T]` represents the standard delivered event.
