# AWS STS provider

```yaml
aws:
  sts:
    instances:
      uploads:
        role_arn: arn:aws:iam::123456789012:role/orders-uploads
        session_name: orders-api
        duration: 30m
```

```go
session, err := sts.Open(ctx, snapshot, source, sts.Config{Instance: "uploads"})
```

Pass the derived session to the services that should use the role. The provider
reads from the builder snapshot and supports an optional `external_id` field.
