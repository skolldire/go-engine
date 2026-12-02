# Migration

| Previous identifier | Replacement |
| --- | --- |
| Manual wiring of named Kinesis streams (no legacy go-engine provider) | `kinesis.Open` with a named entry under `aws.kinesis.instances` |
