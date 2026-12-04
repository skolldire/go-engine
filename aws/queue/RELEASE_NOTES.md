# v0.1.0

Introduces named standard SQS queue send and consume, typed JSON helpers,
visibility renewal and an in-memory fake.

- Batch receive, deletion and visibility extension reduce SQS calls when
  `Workers` is greater than one. Defaults retain one worker with a 10 ms
  acknowledgement collection window. See MIGRATION.md for timing controls.
- Consumer handlers isolate panics, support receive-count backoff and can send
  permanent failures to an application-provided dead-letter sink.
- `ConsumeJSON` recognizes explicitly selected SNS, S3 and EventBridge wire formats.
