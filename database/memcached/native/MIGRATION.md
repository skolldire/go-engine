# Migrate the Memcached adapter

Import `github.com/skolldire/go-engine/database/memcached/native`. Assemble a configured client in your application. Use `Native()` for native commands.

| Legacy identifier | Status | Migration |
|---|---|---|
| `database/memcached/pkg/database/memcached.Config` | Migration with API changes | Start from `DefaultConfig()` and set Servers, Timeout and MaxIdleConns. Apply namespaces at the caller. |
| `database/memcached/pkg/database/memcached.DefaultExpiration` | Migration with API changes | Choose expiration using the native `memcache.Item.Expiration` field, expressed in seconds under the Memcached protocol. |
| `database/memcached/pkg/database/memcached.DefaultMaxIdleConns` | Migration with API changes | `DefaultConfig().MaxIdleConns` is 2 per server. |
| `database/memcached/pkg/database/memcached.DefaultTimeout` | Migration with API changes | `DefaultConfig().Timeout` is 5 seconds per native I/O deadline. |
| `database/memcached/pkg/database/memcached.ErrConnection` | Migration with API changes | Check the underlying SDK connection or context error after Ping or a command. |
| `database/memcached/pkg/database/memcached.ErrInvalidValue` | Migration with API changes | Check native command errors and validate application-specific values before calling the SDK. |
| `database/memcached/pkg/database/memcached.ErrKeyNotFound` | Migration with API changes | Match `memcache.ErrCacheMiss`. |
| `database/memcached/pkg/database/memcached.MemcachedClient` | Migration with API changes | Use the adapter `Client`, and `Native()` to access the SDK. |
| `database/memcached/pkg/database/memcached.MemcachedClient.Add` | Discarded | Use the corresponding native `Add` command through `client.Native()`. The native socket timeout bounds I/O. The caller owns the key namespace. |
| `database/memcached/pkg/database/memcached.MemcachedClient.Decrement` | Discarded | Use the corresponding native `Decrement` command through `client.Native()`. The native socket timeout bounds I/O. The caller owns the key namespace. |
| `database/memcached/pkg/database/memcached.MemcachedClient.Delete` | Discarded | Use the corresponding native `Delete` command through `client.Native()`. The native socket timeout bounds I/O. The caller owns the key namespace. |
| `database/memcached/pkg/database/memcached.MemcachedClient.EnableLogging` | Discarded | Attach caller-owned slog or an explicit decorator at the application boundary. |
| `database/memcached/pkg/database/memcached.MemcachedClient.FlushAll` | Discarded | Use the SDK FlushAll only in operator-controlled workflows against confirmed endpoints. |
| `database/memcached/pkg/database/memcached.MemcachedClient.Get` | Discarded | Use the corresponding native `Get` command through `client.Native()`. The native socket timeout bounds I/O. The caller owns the key namespace. |
| `database/memcached/pkg/database/memcached.MemcachedClient.GetMulti` | Discarded | Use the corresponding native `GetMulti` command through `client.Native()`. The native socket timeout bounds I/O. The caller owns the key namespace. |
| `database/memcached/pkg/database/memcached.MemcachedClient.Increment` | Discarded | Use the corresponding native `Increment` command through `client.Native()`. The native socket timeout bounds I/O. The caller owns the key namespace. |
| `database/memcached/pkg/database/memcached.MemcachedClient.KeyName` | Discarded | Apply the namespace at the repository boundary before issuing native commands. |
| `database/memcached/pkg/database/memcached.MemcachedClient.Ping` | Migration with API changes | `client.Ping(ctx)` probes each server synchronously. The SDK bounds native I/O using its Timeout. |
| `database/memcached/pkg/database/memcached.MemcachedClient.Replace` | Discarded | Use the corresponding native `Replace` command through `client.Native()`. The native socket timeout bounds I/O. The caller owns the key namespace. |
| `database/memcached/pkg/database/memcached.MemcachedClient.Set` | Discarded | Use the corresponding native `Set` command through `client.Native()`. The native socket timeout bounds I/O. The caller owns the key namespace. |
| `database/memcached/pkg/database/memcached.NewClient` | Migration with API changes | `Open(ctx, cfg, Dependencies{})`. Call Ping explicitly for a startup connectivity check. |
| `database/memcached/pkg/database/memcached.Service` | Migration with API changes | Declare an interface with only the operations the consuming repository needs. |
