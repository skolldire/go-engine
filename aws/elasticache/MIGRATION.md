# Migration

| Previous identifier | Replacement |
| --- | --- |
| Application-managed ElastiCache token signing (no legacy go-engine adapter) | Use `elasticache.New` and call `Token` on connection initialization. |
