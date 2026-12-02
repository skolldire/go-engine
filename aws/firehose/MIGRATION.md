# Migration

| Previous identifier | Replacement |
| --- | --- |
| Application-managed Firehose calls (no legacy go-engine adapter) | Use `firehose.New` and `PutJSON` to publish typed records. |
