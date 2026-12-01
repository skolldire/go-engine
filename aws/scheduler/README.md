# AWS EventBridge Scheduler

Bind a client to an existing standard SQS queue and IAM execution role.
Infrastructure supplies their ARNs in Config. Application code calls:

```go
id, err := reminders.Schedule(ctx, "order-42-reminder", when, reminder)
// Later, if needed:
err = reminders.Cancel(ctx, id)
```

Give each pending delivery a name unique within its schedule group. The
return value is that name. Schedule serializes the Go value to JSON and
delivers it as the SQS message body. Receive it with `queue.ConsumeJSON[T]`
or decode it with `encoding/json`. AWS removes the schedule after it completes.
The scheduler converts times to UTC and rounds fractional seconds up.
AWS documents delivery precision of 60 seconds.
[Schedule types](https://docs.aws.amazon.com/scheduler/latest/UserGuide/schedule-types.html)

Cancel succeeds if the schedule is already absent. An invocation that has
already started may still reach SQS. Use the application's own duplicate
handling for the queue consumer.

The execution role must trust Scheduler and permit `sqs:SendMessage` on the
target. Provision the queue and role outside the business path.
[Templated SQS targets](https://docs.aws.amazon.com/scheduler/latest/UserGuide/managing-targets-templated.html)

Use `schedulertest.New()` to capture pending deliveries in application tests.
Run `make aws-emulator-test` for real delivery and cancellation in AWS Emulator.
IAM and SQS SDK dependencies are used solely by the integration fixture.
