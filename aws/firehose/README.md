# Amazon Data Firehose

Send typed Go values to a named delivery stream as newline-delimited JSON.

```go
stream, err := firehose.New(session, firehose.Config{StreamName: "order-archive"})
id, err := firehose.PutJSON(ctx, stream, event)
```

Check both errors before continuing. The record limit is 1000 KiB including
the newline. The returned ID confirms that Firehose accepted the record.
Delivery to the configured destination happens asynchronously. Use stable
event IDs if readers need to deduplicate retried records.

Grant the application `firehose:PutRecord` for the stream. The
[builder example](../../examples/assembled-app) archives order events in S3
and verifies delivery with AWS Emulator.

For unit tests, use [`firehosetest.DeliveryStream`](firehosetest/fake.go) and supply callbacks for the operations under test.
