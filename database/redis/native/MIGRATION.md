# Migrate the Redis adapter

Import `github.com/skolldire/go-engine/database/redis/native`. Assemble a configured client in your application. Use `Native()` for native commands.

| Legacy identifier | Status | Migration |
|---|---|---|
| `database/redis/pkg/database/redis.Config` | Migration with API changes | Start from `DefaultConfig()` and set host, port, credentials and DB. TLS is verified by default. Choose `TLS.Enabled = false` for explicit plaintext. `OperationTimeout` bounds the adapter PING. |
| `database/redis/pkg/database/redis.DefaultDialTimeout` | Migration with API changes | `DefaultConfig().DialTimeout` is 5 seconds. |
| `database/redis/pkg/database/redis.DefaultExpiration` | Migration with API changes | Choose a TTL for each native Set. Zero sets no expiry. |
| `database/redis/pkg/database/redis.DefaultPoolSize` | Migration with API changes | `DefaultConfig().PoolSize` is 10. |
| `database/redis/pkg/database/redis.DefaultReadTimeout` | Migration with API changes | `DefaultConfig().ReadTimeout` is 5 seconds. |
| `database/redis/pkg/database/redis.DefaultTimeout` | Migration with API changes | `DefaultConfig().OperationTimeout` is 5 seconds and bounds adapter PING. |
| `database/redis/pkg/database/redis.DefaultWriteTimeout` | Migration with API changes | `DefaultConfig().WriteTimeout` is 5 seconds. |
| `database/redis/pkg/database/redis.ErrConnection` | Migration with API changes | Check the underlying SDK connection or context error after Ping or a command. |
| `database/redis/pkg/database/redis.ErrInvalidValue` | Migration with API changes | Check the error on the native command or validate the value in the caller. |
| `database/redis/pkg/database/redis.ErrKeyNotFound` | Migration with API changes | Match native `redis.Nil`. |
| `database/redis/pkg/database/redis.NewClient` | Migration with API changes | `Open(ctx, cfg, Dependencies{})`. Call Ping explicitly for a startup connectivity check. |
| `database/redis/pkg/database/redis.RedisClient` | Migration with API changes | Use the adapter `Client`, and `Native()` to access the SDK. |
| `database/redis/pkg/database/redis.RedisClient.Client` | Migration with API changes | `client.Native()` returns the go-redis client. |
| `database/redis/pkg/database/redis.RedisClient.Close` | Migration with API changes | `client.Close()` closes owned clients. Borrowers close their own SDK client. |
| `database/redis/pkg/database/redis.RedisClient.Del` | Discarded | Use the corresponding native `Del` command through `client.Native()`. The caller owns the command context and key namespace. |
| `database/redis/pkg/database/redis.RedisClient.Exists` | Discarded | Use the corresponding native `Exists` command through `client.Native()`. The caller owns the command context and key namespace. |
| `database/redis/pkg/database/redis.RedisClient.Expire` | Discarded | Use the corresponding native `Expire` command through `client.Native()`. The caller owns the command context and key namespace. |
| `database/redis/pkg/database/redis.RedisClient.Get` | Discarded | Use the corresponding native `Get` command through `client.Native()`. The caller owns the command context and key namespace. |
| `database/redis/pkg/database/redis.RedisClient.HGet` | Discarded | Use the corresponding native `HGet` command through `client.Native()`. The caller owns the command context and key namespace. |
| `database/redis/pkg/database/redis.RedisClient.HGetAll` | Discarded | Use the corresponding native `HGetAll` command through `client.Native()`. The caller owns the command context and key namespace. |
| `database/redis/pkg/database/redis.RedisClient.HSet` | Discarded | Use the corresponding native `HSet` command through `client.Native()`. The caller owns the command context and key namespace. |
| `database/redis/pkg/database/redis.RedisClient.Incr` | Discarded | Use the corresponding native `Incr` command through `client.Native()`. The caller owns the command context and key namespace. |
| `database/redis/pkg/database/redis.RedisClient.IncrBy` | Discarded | Use the corresponding native `IncrBy` command through `client.Native()`. The caller owns the command context and key namespace. |
| `database/redis/pkg/database/redis.RedisClient.KeyName` | Discarded | Apply the namespace to keys at the repository boundary before issuing native commands. |
| `database/redis/pkg/database/redis.RedisClient.LPush` | Discarded | Use the corresponding native `LPush` command through `client.Native()`. The caller owns the command context and key namespace. |
| `database/redis/pkg/database/redis.RedisClient.LRange` | Discarded | Use the corresponding native `LRange` command through `client.Native()`. The caller owns the command context and key namespace. |
| `database/redis/pkg/database/redis.RedisClient.Ping` | Migration with API changes | `client.Ping(ctx)` can be registered with health.CheckerFunc. |
| `database/redis/pkg/database/redis.RedisClient.Pipeline` | Discarded | Use the corresponding native `Pipeline` command through `client.Native()`. The caller owns the command context and key namespace. |
| `database/redis/pkg/database/redis.RedisClient.RPop` | Discarded | Use the corresponding native `RPop` command through `client.Native()`. The caller owns the command context and key namespace. |
| `database/redis/pkg/database/redis.RedisClient.SAdd` | Discarded | Use the corresponding native `SAdd` command through `client.Native()`. The caller owns the command context and key namespace. |
| `database/redis/pkg/database/redis.RedisClient.SAddWithExpire` | Discarded | Compose native SAdd and Expire in a TxPipelined callback. Preserve application ownership of keys and TTL. |
| `database/redis/pkg/database/redis.RedisClient.SCard` | Discarded | Use the corresponding native `SCard` command through `client.Native()`. The caller owns the command context and key namespace. |
| `database/redis/pkg/database/redis.RedisClient.SIsMember` | Discarded | Use the corresponding native `SIsMember` command through `client.Native()`. The caller owns the command context and key namespace. |
| `database/redis/pkg/database/redis.RedisClient.SMembers` | Discarded | Use the corresponding native `SMembers` command through `client.Native()`. The caller owns the command context and key namespace. |
| `database/redis/pkg/database/redis.RedisClient.SRem` | Discarded | Use the corresponding native `SRem` command through `client.Native()`. The caller owns the command context and key namespace. |
| `database/redis/pkg/database/redis.RedisClient.Set` | Discarded | Use the corresponding native `Set` command through `client.Native()`. The caller owns the command context and key namespace. |
| `database/redis/pkg/database/redis.RedisClient.SetNX` | Discarded | Use the corresponding native `SetNX` command through `client.Native()`. The caller owns the command context and key namespace. |
| `database/redis/pkg/database/redis.RedisClient.TTL` | Discarded | Use the corresponding native `TTL` command through `client.Native()`. The caller owns the command context and key namespace. |
| `database/redis/pkg/database/redis.RedisClient.TxPipeline` | Discarded | Use the corresponding native `TxPipeline` command through `client.Native()`. The caller owns the command context and key namespace. |
| `database/redis/pkg/database/redis.RedisClient.ZAdd` | Discarded | Use the corresponding native `ZAdd` command through `client.Native()`. The caller owns the command context and key namespace. |
| `database/redis/pkg/database/redis.RedisClient.ZAddMulti` | Discarded | Use the native `client.Native().ZAdd(ctx, key, members...)` variadic command. |
| `database/redis/pkg/database/redis.RedisClient.ZRange` | Discarded | Use the corresponding native `ZRange` command through `client.Native()`. The caller owns the command context and key namespace. |
| `database/redis/pkg/database/redis.RedisClient.ZRem` | Discarded | Use the corresponding native `ZRem` command through `client.Native()`. The caller owns the command context and key namespace. |
| `database/redis/pkg/database/redis.RedisClient.ZScore` | Discarded | Use the corresponding native `ZScore` command through `client.Native()`. The caller owns the command context and key namespace. |
