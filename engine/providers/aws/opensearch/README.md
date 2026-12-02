# OpenSearch builder provider

```yaml
aws:
  opensearch:
    instances:
      orders-search:
        endpoint: https://search-orders-example.us-east-1.es.amazonaws.com
        index: orders
```

```go
orders, err := opensearch.Open[Order](ctx, snapshot, session, opensearch.Config{Instance: "orders-search"}, adapter.Dependencies{})
```

The provider validates the selected profile and constructs the typed client.
The builder owns the AWS session and configuration source.
