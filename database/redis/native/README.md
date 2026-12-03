# Redis adapter

This module uses `github.com/redis/go-redis/v9` and accepts a configuration value. Standalone applications assemble it directly.

```go
cfg := redis.DefaultConfig()
c, err := redis.Open(ctx, cfg, redis.Dependencies{})
if err != nil {
    return err
}
defer c.Close()
```

Redis dials lazily. TLS verifies the server by default. Use `cfg.TLS.Enabled = false` when connecting to an explicitly plaintext endpoint. Use your context deadline for native commands and set TTL on each write.

Use `c.Native().Set(ctx, "orders:42", "ready", time.Minute).Err()` to store an expiring value. Pass an SDK client through `Dependencies{Client: client}` to borrow it. The caller owns borrowed clients. Health and retry composition belong to the caller.

Run `GOWORK=off go test -race ./...`. Set `GO_ENGINE_TEST_REDIS_ADDR` to qualify a local test service. The versioned examples are under `examples/standalone/database/redis/native`.

See the [SDK documentation](https://github.com/redis/go-redis/blob/v9.23.0/options.go).

Use `Dependencies.CredentialsProvider` to obtain credentials when a physical
connection authenticates. Keep the static username and password empty. Use
`conn_max_lifetime` to limit reuse of a connection.
