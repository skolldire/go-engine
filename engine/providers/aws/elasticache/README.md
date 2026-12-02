# ElastiCache builder provider

`Open` reads a named entry in `redis.instances`. It supplies signed IAM
credentials through the Redis connection hook and requires verified TLS.

```yaml
redis:
  instances:
    cache:
      host: cache-endpoint.example.cache.amazonaws.com
      port: 6379
      cache_name: orders-cache
      username: app-user
      tls:
        enabled: true
```

This provider uses a direct Redis client. Set `cache_name` to the name of a
replication group with cluster mode disabled. Serverless and cluster-mode
enabled deployments require a cluster-capable client. Set `tls.ca_file` if the certificate chain requires a private CA.
Omit the static password. The pool defaults to an 11-hour maximum connection
lifetime so subsequent operations reconnect before the 12-hour IAM session
limit. Changing `conn_max_lifetime` lets callers choose a shorter rotation period.
