# AWS Step Functions

Configure a client with the ARN of a deployed **Standard** state machine.
Then start and inspect executions with Go values:

```go
id, err := workflow.Start(ctx, "order-42", order)
// Poll Describe using a caller-owned context and interval.
execution, err := workflow.Describe(ctx, id)
output, err := stepfunctions.Result[OrderResult](execution)
```

Handle the errors after each call. The execution ID is opaque and can be
persisted for later inspection. Describe returns a snapshot and can lag
behind the actual execution. Result uses the existing snapshot, returns
`ErrPending` while execution is pending, and reports unsuccessful
terminal executions with `ExecutionError`. The error message omits the
workflow's detailed failure cause. Result decodes JSON into the requested
Go type and does not make a second service call.
[DescribeExecution](https://docs.aws.amazon.com/step-functions/latest/apireference/API_DescribeExecution.html)

Define the state machine, execution role and transitions in infrastructure.
The runtime identity needs permission to start the configured workflow and
describe its executions. This adapter uses names of up to 80 letters, digits,
dashes or underscores. Pass a stable execution name when the caller needs
the Standard StartExecution retry behavior.
[StartExecution](https://docs.aws.amazon.com/step-functions/latest/apireference/API_StartExecution.html)

Use `stepfunctionstest.New` for unit tests. Run `make aws-emulator-test` to
provision a temporary state machine and verify the typed input, success
output and failure state. The IAM SDK is used only by the integration test.
