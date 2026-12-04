# Migration

| Legacy identifier | Replacement | Behavior change |
|---|---|---|
| `aws/pkg/clients/sqs.Cliente.CreateQueue` | Infrastructure provisioning | Keep queue creation and redrive policy outside the application. Local tests can provision through Raw. |
| `aws/pkg/clients/sqs.Cliente.SendMessage` | `Client.Send` | Construct with a queue name. Use a Go string map for attributes. |
| `aws/pkg/clients/sqs.Cliente.SendJSON` | `SendJSON[T]` | The port serializes the message and owns AWS attribute conversion. |
| `aws/pkg/clients/sqs.Cliente.ReceiveMessages` | `Client.Consume` or `ConsumeJSON[T]` | Each successful handler acknowledges the delivery. Handler failure leaves it for SQS redelivery. |
| `aws/pkg/clients/sqs.Cliente.DeleteMessage` | Successful handler return from `Consume` | The adapter owns acknowledgement and receipt handles. |
| `aws/pkg/clients/sqs.Cliente.ChangeMessageVisibility` | `ConsumeOptions.Visibility` | The adapter extends visibility while the handler runs. |
| `aws/pkg/clients/sqs.Cliente` | `queue.Client` | Bound to one logical queue name. |
| `aws/pkg/clients/sqs.Config` | `queue.Config` and `core.Config` | Queue name and shared AWS settings are separate. |
| `aws/pkg/clients/sqs.DefaultTimeout` | `core.DefaultConfig` | Session supplies the request timeout. |
| `aws/pkg/clients/sqs.ErrCreateQueue` | Provisioning errors | Queue creation is an infrastructure operation. |
| `aws/pkg/clients/sqs.ErrDeleteMessage` | Acknowledgement error from `Consume` | Match the corresponding `core` sentinel or inspect the cause. |
| `aws/pkg/clients/sqs.ErrDeleteQueue` | Provisioning errors | Queue deletion is an infrastructure operation. |
| `aws/pkg/clients/sqs.ErrGetQueueURL` | Name-resolution error from the operation | The client handles queue URLs. |
| `aws/pkg/clients/sqs.ErrInvalidInput` | `core.ErrInvalidInput` | Configuration failures identify a field with `ConfigError`. |
| `aws/pkg/clients/sqs.ErrListQueues` | `Raw` | Keep queue discovery and provisioning outside business flows. |
| `aws/pkg/clients/sqs.ErrReceiveMessages` | Error returned by `Consume` | Use shared sentinels or unwrap the cause. |
| `aws/pkg/clients/sqs.ErrSendMessage` | Error returned by `Send` | Use shared sentinels or unwrap the cause. |
| `aws/pkg/clients/sqs.NewClient` | `queue.New` | Pass the shared AWS session explicitly. |
| `aws/pkg/clients/sqs.Service` | `queue.Queue` | The app port handles delivery lifetime and acknowledgement. |
| `aws/pkg/clients/sqs.Cliente.DeleteQueue` | Infrastructure provisioning | Use Raw in local integration tests. |
| `aws/pkg/clients/sqs.Cliente.EnableLogging` | Middleware | Inject the caller's logging policy. |
| `aws/pkg/clients/sqs.Cliente.GetURLQueue` | Automatic resolution | The client caches the URL internally. |
| `aws/pkg/clients/sqs.Cliente.ListQueue` | `Raw` | Inventory only. |
| `aws/pkg/testutil.MockSQSClient` | Use `queuetest.New` for the application port, or AWS Emulator for SDK behavior and administrative commands. |
| `aws/pkg/testutil.MockSQSClient.CreateQueue` | Use `queuetest.New` for the application port, or AWS Emulator for SDK behavior and administrative commands. |
| `aws/pkg/testutil.MockSQSClient.DeleteMessage` | Use `queuetest.New` for the application port, or AWS Emulator for SDK behavior and administrative commands. |
| `aws/pkg/testutil.MockSQSClient.DeleteQueue` | Use `queuetest.New` for the application port, or AWS Emulator for SDK behavior and administrative commands. |
| `aws/pkg/testutil.MockSQSClient.EnableLogging` | Use `queuetest.New` for the application port, or AWS Emulator for SDK behavior and administrative commands. |
| `aws/pkg/testutil.MockSQSClient.GetURLQueue` | Use `queuetest.New` for the application port, or AWS Emulator for SDK behavior and administrative commands. |
| `aws/pkg/testutil.MockSQSClient.ListQueue` | Use `queuetest.New` for the application port, or AWS Emulator for SDK behavior and administrative commands. |
| `aws/pkg/testutil.MockSQSClient.ReceiveMessages` | Use `queuetest.New` for the application port, or AWS Emulator for SDK behavior and administrative commands. |
| `aws/pkg/testutil.MockSQSClient.SendJSON` | Use `queuetest.New` for the application port, or AWS Emulator for SDK behavior and administrative commands. |
| `aws/pkg/testutil.MockSQSClient.SendMessage` | Use `queuetest.New` for the application port, or AWS Emulator for SDK behavior and administrative commands. |
| `aws/pkg/testutil.NewMockSQSClient` | Use `queuetest.New` for the application port, or AWS Emulator for SDK behavior and administrative commands. |

## Consumer batching

`DefaultConsumeOptions` retains one worker, 10-second polling and a 30-second
visibility lease. Raise `Workers` to enable concurrent deliveries.
`BatchSize` defaults to 10 in the constructor and is capped by `Workers`.
Struct literals with zero `BatchSize` receive one message at a time.
Acknowledgements use `DeleteMessageBatch`; the default collection window is 10 ms
and closes early when the received batch is finished. Set `BatchSize: 1` and
`AckWindow: 0` for single-delivery immediate acknowledgement timing.
Visibility extensions run at half of `Visibility` and combine eligible receipt
handles. A failed extension cancels the affected delivery context.

Retry backoff is opt-in through `RetryBase` and `RetryMax`. With zero
`RetryBase`, handler failures use the existing SQS visibility timeout.

If SQS omits the receive count, the delivery uses attempt 1. The
`OnHandlerError` observer also receives visibility and final acknowledgement
failures. On shutdown, pending acknowledgements share a budget of up to five
seconds, capped by the session timeout.
