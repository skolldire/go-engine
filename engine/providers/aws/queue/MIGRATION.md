# Migration

| Legacy identifier | Replacement | Behavior change |
|---|---|---|
| `aws/provider/sqs.New` | `Open` | Pass an alias and AWS session. Keep the returned queue in a Go variable. |
| `aws/provider/sqs.From` | Value returned from `Open` | Pass the queue directly into the consumer. |
| `aws/provider/sqs.ConfigKey` | `aws.queue.instances` | Configure instances by name. |
| `aws/provider/sqs.Provider` | Stateless `Open` function | Keep constructed values in the application. |
