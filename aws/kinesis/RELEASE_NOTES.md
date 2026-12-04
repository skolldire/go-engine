# v0.1.0

- Publish Go values as JSON to a named Kinesis stream.
- Consume typed records in shard order, replay retained history and resume from caller-owned checkpoints.

- `DecodeRecord` exposes the polling decoder for adapters that receive Kinesis
  records through another transport.
