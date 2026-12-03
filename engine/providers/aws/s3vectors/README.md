# S3 Vectors builder provider

```yaml
aws:
  s3vectors:
    instances:
      support-cases:
        bucket: support-vectors
        index: cases
        dimension: 3
```

```go
client, err := s3vectors.Open[Case](ctx, snapshot, session, s3vectors.Config{Instance: "support-cases"}, adapter.Dependencies{})
```

The provider validates the selected profile and constructs a typed client.
