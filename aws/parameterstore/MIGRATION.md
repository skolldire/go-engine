# Migration

Replace application code that pulls individual parameters and assigns them
to settings with a Parameter Store configuration source.

| Previous API | Migration |
|---|---|
| `aws/pkg/clients/ssm.SSMClient.GetParameter` | Use an `aws/secrets` client as the store and bind the parameter to a configuration field with `parameterstore.New`. |
