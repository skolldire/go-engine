# Migration

The distributed limiter has no legacy identifier.

| Existing API | Migration |
|---|---|
| `ratelimit.Limiter.Allow(n)` | Use `Allow(ctx, key, n)` for a Redis-backed budget. Handle denial and Redis errors separately. |
| `ratelimit.Limiter.Wait(ctx, n)` | Use the local limiter for blocking FIFO admission. With Redis, use the returned retry delay to implement the application's waiting policy. |
