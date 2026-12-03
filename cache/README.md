# cache

Use cache-aside with a Redis or Memcached store that implements `Store[V]`.
Implement `Get` with a distinct miss result and `Put` with the supplied TTL.

```go
products, err := cache.New(cache.DefaultConfig(), cache.Dependencies[Product]{Store: store})
// Check err before using products.
product, err := products.GetOrLoad(ctx, key, loadProduct)
```

A cache instance coalesces simultaneous misses for the same key within one
process. Each caller can cancel its wait. The shared load uses the first
caller's context values and its own configured timeout. Use the same loader for
a key and include tenant or other result-affecting inputs in that key.
Store and loader errors propagate; loader failures are never cached.

The store owns expiry, eviction and serialization.
