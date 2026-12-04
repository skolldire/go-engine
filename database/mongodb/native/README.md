# MongoDB adapter

This module uses `go.mongodb.org/mongo-driver` and accepts a configuration value. Standalone applications assemble it directly.

```go
cfg := mongodb.DefaultConfig()
cfg.URI = "mongodb://127.0.0.1:27017"
cfg.Database = "orders"
c, err := mongodb.Open(ctx, cfg, mongodb.Dependencies{})
if err != nil {
    return err
}
defer c.Disconnect(ctx)
```

Open validates the native URI and starts monitoring. Ping verifies availability on demand. The native URI controls TLS and authentication. MongoDB SRV resolution runs inside the driver URI parser.

Use `c.Collection("events").InsertOne(ctx, bson.M{"status": "ready"})` to insert into the configured database. Pass an SDK client through `Dependencies{Client: client}` to borrow it. The caller owns borrowed clients. Health and retry composition belong to the caller.

Run `GOWORK=off go test -race ./...`. Set `GO_ENGINE_TEST_MONGODB_URI` to qualify a local test service. The versioned examples are under `examples/standalone/database/mongodb/native`.

See the [SDK documentation](https://pkg.go.dev/go.mongodb.org/mongo-driver@v1.17.10/mongo).
