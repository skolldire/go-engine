# Memcached adapter

This module uses `github.com/bradfitz/gomemcache` and accepts a configuration value. Standalone applications assemble it directly.

```go
cfg := memcached.DefaultConfig()
c, err := memcached.Open(ctx, cfg, memcached.Dependencies{})
if err != nil {
    return err
}
defer c.Close()
```

Open resolves server addresses. The SDK dials on demand. DNS resolution and PING run synchronously. PING checks the context before and after checking servers and uses the native socket timeout per I/O deadline. Shutdown callers should stop work before closing the idle pool.

Use `c.Native().Set(&memcache.Item{Key: "orders:42", Value: []byte("ready"), Expiration: 60})` to store an expiring value. Pass an SDK client through `Dependencies{Client: client}` to borrow it. The caller owns borrowed clients. Health and retry composition belong to the caller.

Run `GOWORK=off go test -race ./...`. Set `GO_ENGINE_TEST_MEMCACHED_ADDR` to qualify a local test service. The versioned examples are under `examples/standalone/database/memcached/native`.

See the [SDK documentation](https://pkg.go.dev/github.com/bradfitz/gomemcache/memcache).
