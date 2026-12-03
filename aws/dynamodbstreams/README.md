# DynamoDB Streams

Consume typed changes from a stream-enabled DynamoDB table.

```go
client, err := dynamodbstreams.New(session, dynamodbstreams.Config{Table: "orders"})
err = dynamodbstreams.Consume(ctx, client, checkpoints, handleOrderChange)
```

Check each error before continuing. The handler receives a `Change[Order]`
with the operation, event ID, shard, sequence, key and available old and new
images. Use `dynamodbav` tags on the Go type. Images omitted by the configured
stream view type are nil. The typed key contains only the table's key fields.

Without a checkpoint, a shard starts at the oldest retained record. The
consumer saves a checkpoint after the handler succeeds and resumes immediately
after that sequence. A nil store replays retained changes. Use a separate
store per logical consumer and make the handler idempotent to tolerate a
successful handler followed by an unsuccessful checkpoint write. The
consumer discovers new shards and drains a known parent before its child.
It resolves the current stream ARN at the beginning of each call. Restart
consumption if the table's stream is replaced.

The identity needs `dynamodb:DescribeTable`, `dynamodb:DescribeStream`,
`dynamodb:GetShardIterator` and `dynamodb:GetRecords`. See the
[builder example](../../examples/assembled-app) for a persistent SQLite
projection and checkpoints verified with AWS Emulator.

For unit tests, use [`dynamodbstreamstest.Stream`](dynamodbstreamstest/fake.go) and supply callbacks for the operations under test.
