# v0.1.0

- Consume typed key and item images for inserts, updates and deletes.
- Resume per-shard processing from the last successful checkpoint.

- `DecodeEvent` converts a DynamoDB Streams Lambda wire record into the same
  typed `Change[T]` used by polling consumers.
