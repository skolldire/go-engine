# Migration

| Previous identifier | Replacement |
| --- | --- |
| Application-managed Kinesis JSON publication (no legacy go-engine adapter) | `kinesis.PublishJSON` |
| Application-managed shard iteration and cursor storage | `kinesis.Consume` with a caller-owned `CheckpointStore` |
