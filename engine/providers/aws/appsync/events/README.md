# AppSync Events builder provider

```yaml
aws:
  appsync:
    events:
      instances:
        order-updates:
          endpoint: https://example.appsync-api.us-east-1.amazonaws.com
```

```go
publisher, err := events.Open[OrderSaved](ctx, snapshot, session, events.Config{Instance: "order-updates"}, adapter.Dependencies{})
```

The provider loads the named HTTP endpoint from the builder snapshot. Supply
an AWS session authorized to publish to the target namespace.
