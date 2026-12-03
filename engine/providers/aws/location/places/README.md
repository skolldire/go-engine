# Location Places builder provider

```yaml
aws:
  location:
    places:
      instances:
        delivery-addresses:
          countries: [USA]
          max_results: 5
```

```go
client, err := places.Open(ctx, snapshot, session, places.Config{Instance: "delivery-addresses"}, adapter.Dependencies{})
```

The builder resolves a named profile from the snapshot. This adapter validates
the default country filter and result limit.
