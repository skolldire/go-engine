# AWS Kinesis Data Streams

Publish and consume typed JSON with a shared AWS session. The stream name is
the only required client setting.

```go
stream, err := kinesis.New(session, kinesis.Config{Name: "order-changes"})
pos, err := kinesis.PublishJSON(ctx, stream, "order-42", change)
err = kinesis.Consume(ctx, stream, nil, handleOrderChange)
```

Check each error before proceeding. The handler takes
`func(context.Context, kinesis.Record[OrderChange]) error`. Send writes for a
given key sequentially. Pass the previous `pos` as the last argument to
`PublishJSON` when you require strictly increasing sequence numbers.

Consumers read each shard in order. Calling `Consume` with a nil store starts
from the oldest retained records. Supply a separate `CheckpointStore` for each
logical consumer that needs to resume. A checkpoint is saved only after the
handler succeeds. If the process or checkpoint write fails after applying a
change, a resumed consumer may receive that change again. Make the handler
idempotent when side effects require it.

The consumer discovers the shards when it starts. This version targets
streams with a stable shard topology during consumption. Order is per shard.
The application provisions the stream and manages the consumer's lifetime.
A deployment typically grants `kinesis:PutRecord`, `kinesis:ListShards`,
`kinesis:GetShardIterator` and `kinesis:GetRecords` on the selected stream.

See the [standalone examples](../../examples/standalone/aws/kinesis) and
[builder example](../../examples/assembled-app). `make example-e2e` exercises
typed publication, ordered consumption and replay with AWS Emulator.

For unit tests, use [`kinesistest.Stream`](kinesistest/fake.go) and supply callbacks for the operations under test.

Use `NewWithDependencies` with matching injection and extraction hooks to
propagate trace context. `Consume` gives each handler the context and headers of
its record. Only records with propagated headers use the reserved
`_go_engine_kinesis_v1` JSON envelope. Plain JSON records are still readable.
