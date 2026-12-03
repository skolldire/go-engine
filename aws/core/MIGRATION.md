# Migration

| Legacy identifier | Replacement | Behavior change |
|---|---|---|
| `aws/provider/awsbase.Config` | `core.Config` | Uses the SDK credential chain and an optional shared endpoint. |
| `aws/provider/awsbase.Load` | `core.Load` | Returns an explicit session to inject into clients. |
