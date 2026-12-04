# ratelimit/redis

Share a token bucket per key across replicas connected to the same Redis service.

```go
client := redis.NewClient(&redis.Options{Addr: addr, MaxRetries: -1})
cfg := redislimit.Config{Namespace: "exports", RefillInterval: 100 * time.Millisecond, Burst: 5}
limit, err := redislimit.New(cfg, redislimit.Dependencies{Client: client})
// Check err before use.
decision, err := limit.Allow(ctx, tenantID, 1)
```

This policy earns one token every 100 ms and starts with five. Use the same
namespace and policy on every replica. Choose a new namespace when changing
a policy. The application supplies keys, decides how to handle Redis errors,
and owns the client.

A denied decision has a positive `RetryAfter`. Round up to whole seconds for
an HTTP `Retry-After` header. Concurrent requests may spend those tokens first.
An error from Redis is a separate outcome. Use a client without automatic
retries if spending twice after a lost response would matter.

The Lua script uses Redis time and one key per bucket, including in Redis
Cluster. Idle keys expire when the bucket would be full. Redis eviction or
loss of state resets the budget. `RefillInterval` uses whole microseconds.

Run the integration test against Redis 7.

```sh
GO_ENGINE_TEST_REDIS_ADDR=127.0.0.1:6379 go test -race -run TestRedisService ./...
```

## Behavior notes

`Config.Validate` rejects a `Burst` whose refill window (`Burst × RefillInterval`) exceeds 2^52 microseconds. That leaves room for the Redis clock when the Lua script adds credit as a floating-point number. `RefillInterval` must be a positive whole number of microseconds.
