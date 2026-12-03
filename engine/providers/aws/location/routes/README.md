# Location Routes builder provider

```yaml
aws:
  location:
    routes:
      instances:
        delivery-routes:
          travel_mode: Car
          origin:
            latitude: 47.61
            longitude: -122.335
```

```go
client, err := routes.Open(ctx, snapshot, session, routes.Config{Instance: "delivery-routes"}, adapter.Dependencies{})
```

The provider selects a profile with both origin coordinates. The caller
supplies the destination per request.
