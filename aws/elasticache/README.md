# ElastiCache IAM authentication

Get a short-lived IAM token for an ElastiCache Redis OSS or Valkey cache.

```go
signer, err := elasticache.New(session, elasticache.Config{CacheName: "orders-cache", Username: "app-user", Serverless: true})
token, err := signer.Token(ctx)
```

Check each error before continuing. Set the AWS session region to the cache
region. Sign with the resource name, and dial its data endpoint over verified
TLS. The IAM-enabled cache user's ID and username must match. Grant the AWS
identity `elasticache:Connect` for both the cache and user.

The [builder provider](../../engine/providers/aws/elasticache) signs on each
Redis connection initialization. Tokens are credentials and must stay out of
logs and static configuration.

For unit tests, use [`elasticachetest.Signer`](elasticachetest/fake.go) and supply callbacks for the operations under test.
